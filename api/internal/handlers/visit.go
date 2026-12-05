package handlers

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var browserVersion = regexp.MustCompile(`(?:edg|opr|chrome|firefox|version)/([0-9.]+)`)

func visitClient(userAgent string) (string, string) {
	ua := strings.ToLower(userAgent)
	osName := "Unknown"
	switch {
	case strings.Contains(ua, "windows"):
		osName = "Windows"
	case strings.Contains(ua, "android"):
		osName = "Android"
	case strings.Contains(ua, "iphone") || strings.Contains(ua, "ipad"):
		osName = "iOS"
	case strings.Contains(ua, "mac os") || strings.Contains(ua, "macintosh"):
		osName = "macOS"
	case strings.Contains(ua, "linux"):
		osName = "Linux"
	}

	browser := "Unknown"
	switch {
	case strings.Contains(ua, "edg/"):
		browser = "Edge"
	case strings.Contains(ua, "opr/"):
		browser = "Opera"
	case strings.Contains(ua, "firefox/"):
		browser = "Firefox"
	case strings.Contains(ua, "chrome/"):
		browser = "Chrome"
	case strings.Contains(ua, "safari/"):
		browser = "Safari"
	}
	if match := browserVersion.FindStringSubmatch(ua); len(match) == 2 && browser != "Unknown" {
		browser += " " + match[1]
	}
	return osName, browser
}

// RecordVisit stores basic request metadata for usage analytics. It records no
// credentials, request bodies, or authentication tokens.
func (a *API) RecordVisit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodOptions && !strings.HasPrefix(c.Request.URL.Path, "/uploads/") {
			osName, browser := visitClient(c.GetHeader("User-Agent"))
			_, _ = a.db.ExecContext(c.Request.Context(), `
				INSERT INTO visit_logs (id, ip_address, operating_system, browser, path, visited_at)
				VALUES (?, ?, ?, ?, ?, ?)
			`, uuid.NewString(), c.ClientIP(), osName, browser, c.Request.URL.Path, nowISO())
		}
		c.Next()
	}
}
