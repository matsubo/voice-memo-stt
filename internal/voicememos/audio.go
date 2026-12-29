package voicememos

import (
	"path/filepath"
	"strings"
)

// IsAudioFile reports whether name has an extension Voice Memos records with:
// .m4a, or .qta, which newer versions of the app also use.
func IsAudioFile(name string) bool {
	ext := filepath.Ext(name)
	return strings.EqualFold(ext, ".m4a") || strings.EqualFold(ext, ".qta")
}
