package pomodoro

import (
	"strconv"

	"github.com/hatus/tools-cli/internal/config"
)

const usage = "uso: tools pomodoro [foco [pausa [pausa_longa]]] (em minutos) | tools pomodoro report [week|month]"

// parseArgs lê as durações dadas na linha de comando, que valem só para esta
// execução; false se sobra argumento ou algum está fora dos limites.
func parseArgs(args []string) (config.Values, bool) {
	keys := []string{focusKey, shortBreakKey, longBreakKey}
	if len(args) > len(keys) {
		return nil, false
	}
	overrides := config.Values{}
	for i, arg := range args {
		minutes, err := strconv.Atoi(arg)
		field := schemaField(keys[i])
		if err != nil || minutes < field.Min || minutes > field.Max {
			return nil, false
		}
		overrides[keys[i]] = minutes
	}
	return overrides, true
}
