// Run the generated conversations in one Go process for parity.py.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"

	"github.com/j2-ms/cli"
)

func main() {
	var input struct {
		Question cli.Question
		Cases    []struct {
			Term     string
			NoColor  bool
			Renderer cli.Renderer
			Section  cli.Section
		}
	}
	decoder := json.NewDecoder(os.Stdin)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		panic(err)
	}
	out := json.NewEncoder(os.Stdout)
	for _, test := range input.Cases {
		os.Setenv("TERM", test.Term)
		if test.NoColor {
			os.Setenv("NO_COLOR", "")
		} else {
			os.Unsetenv("NO_COLOR")
		}
		reader := bufio.NewReader(strings.NewReader("n\n"))
		var prompt bytes.Buffer
		answer := test.Renderer.Ask(context.Background(), input.Question, &prompt, func() (string, error) {
			return reader.ReadString('\n')
		})
		row := []string{test.Renderer.Render(test.Section), string(answer), prompt.String()}
		if err := out.Encode(row); err != nil {
			panic(err)
		}
	}
}
