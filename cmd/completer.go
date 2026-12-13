package cmd

import "github.com/c-bata/go-prompt"

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}
