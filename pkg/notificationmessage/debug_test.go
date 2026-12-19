package notificationmessage

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDebugText(t *testing.T) {
	require.Equal(t, "[node] token=[redacted]\nhttps://[redacted]@example.org", DebugText("node", "\x1b[34mtoken=xyz\x1b[0m\r\nhttps://user:pass@example.org\x00"))
	require.Empty(t, DebugText("node", "  "))
	require.Len(t, []rune(DebugText("node", strings.Repeat("я", 3000))), 2000)
	for _, key := range []string{"task.debug", "source.debug"} {
		input := "{{ " + key + " }}"
		render := func(text, debug string) string {
			result, err := Render(text, "UTC", time.Now(), map[string]string{key: debug}, []string{key})
			require.NoError(t, err)
			return result
		}
		require.Equal(t, "title\nlink", render("title\n  "+input+" \nlink", ""))
		require.Equal(t, "—", render(input, ""))
		require.Equal(t, "debug —", render("debug "+input, ""))
		require.Equal(t, "title\n{{ task.error }}\nlink", render("title\n"+input+"\nlink", "{{ task.error }}"))
	}
}
