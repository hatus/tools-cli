package sound

import (
	"os"
	"path/filepath"

	"github.com/hatus/cli-kit/xdg"
)

// Dir é TOOLS_CLI_SOUNDS, senão a pasta sounds no diretório de dados do XDG,
// onde o install.sh põe os arquivos.
func Dir() string {
	if dir := os.Getenv("TOOLS_CLI_SOUNDS"); dir != "" {
		return dir
	}
	return filepath.Join(xdg.DataDir("tools-cli"), "sounds")
}
