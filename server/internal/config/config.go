package config

import (
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type Config interface {
	Init(cmd *cobra.Command) error
	Set()
}

// getStringSlice is like viper.GetStringSlice, but a list given as a single
// string, e.g. in an environment variable, can also be separated by commas.
func getStringSlice(key string) []string {
	if value, ok := viper.Get(key).(string); ok {
		list := strings.FieldsFunc(value, func(r rune) bool {
			return r == ',' || unicode.IsSpace(r)
		})

		// a lone comma must not become an empty list, which can mean "allow all"
		if len(list) > 0 {
			return list
		}
	}

	return viper.GetStringSlice(key)
}
