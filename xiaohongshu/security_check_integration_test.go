//go:build integration

// 集成测试：起无头浏览器，用本地 httptest 页面模拟详情页「被重定向到安全验证页」，不触网、不需登录。
// 搜索页的同类情形由上游 search_ready_integration_test.go 覆盖。
// 手动跑：go test -tags integration ./xiaohongshu/ -run TestDetailVerificationFailsFast
package xiaohongshu

import (
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/xpzouying/xiaohongshu-mcp/browser"
	"github.com/xpzouying/xiaohongshu-mcp/errors"
)

func TestDetailVerificationFailsFast(t *testing.T) {
	// 原页面先挂载、过 300ms 再被脚本跳到验证页，和线上观察到的顺序一致。
	mux := http.NewServeMux()
	mux.HandleFunc("/explore/abc", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body><script>
			setTimeout(() => location.replace("/website-login/captcha?redirectPath=x&verifyUuid=1"), 300)
		</script></body></html>`))
	})
	mux.HandleFunc("/website-login/captcha", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><body>安全验证</body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	b := browser.NewBrowser(true)
	defer b.Close()
	page := b.NewPage()
	defer func() { _ = page.Close() }()

	require.NoError(t, page.Navigate(srv.URL+"/explore/abc"))
	start := time.Now()
	loaded, err := waitNoteDetailLoaded(page, "abc", 15*time.Second)
	require.False(t, loaded)
	require.True(t, stderrors.Is(err, errors.ErrVerificationRequired), "got %v", err)
	require.Less(t, time.Since(start), 5*time.Second)
}
