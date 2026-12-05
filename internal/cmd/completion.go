package cmd

//spellchecker:words bytes context strings github cobra ggman internal pkglib exit
import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"go.tkw01536.de/ggman/internal/env"
	"go.tkw01536.de/pkglib/exit"
)

//spellchecker:words compinit compdef shellrc ggcd ggcode ggcursor ggagy ggshow ggdo funcstack COMPREPLY compgen CWORD esac

func NewCompletionCmd() *cobra.Command {
	impl := new(completion)

	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate a ggman tab completion script for a shell",
		Long: fmt.Sprintf(`Completion generates a tab completion script.
The shell name must be passed as the first argument.

Supported shells:

- bash
- zsh
- fish
- powershell

Installation is shell-dependent.

Bash:

    $ source <(%[1]s completion bash)

    # To load completions for each session, execute once:
    # Linux:
    $ %[1]s completion bash > /etc/bash_completion.d/%[1]s
    # macOS:
    $ %[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s

Zsh:

    # Enable completion if not already enabled:
    $ echo "autoload -U compinit; compinit" >> ~/.zshrc

    # Install:
    $ %[1]s completion zsh > "${fpath[1]}/_%[1]s"

    # Restart shell for effect.

fish:

    $ %[1]s completion fish | source

    # Persistent:
    $ %[1]s completion fish > ~/.config/fish/completions/%[1]s.fish

PowerShell:

    PS> %[1]s completion powershell | Out-String | Invoke-Expression

    # Persistent:
    PS> %[1]s completion powershell > %[1]s.ps1
    # Source this file from the PowerShell profile.
`, "ggman"),
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),

		PreRunE: func(cmd *cobra.Command, args []string) error {
			return impl.ParseArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return impl.Exec(cmd, args)
		},
	}
}

type completion struct {
	Positional struct {
		Shell string
	}
}

var errNoShell = exit.NewErrorWithCode("failed to determine shell: no shell name provided", env.ExitCommandArguments)

func (c *completion) ParseArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return errNoShell
	}

	c.Positional.Shell = args[0]
	return nil
}

func (c *completion) Exec(cmd *cobra.Command, args []string) error {
	var err error
	out := cmd.OutOrStdout()
	switch args[0] {
	case "bash":
		err = genBashCompletionWithShellRC(cmd.Root(), out)
	case "zsh":
		err = genZshCompletionWithShellRC(cmd.Root(), out)
	case "fish":
		err = cmd.Root().GenFishCompletion(out, true)
	case "powershell":
		err = cmd.Root().GenPowerShellCompletionWithDesc(out)
	default:
		panic("never reached")
	}
	if err != nil {
		return fmt.Errorf("%w: %w", errGenericOutput, err)
	}
	return nil
}

const bashRepoCompletion = `
__ggman_complete_repo()
{
    if [[ ${COMP_CWORD} -ne 1 ]]; then
        return
    fi
    local cur="${COMP_WORDS[COMP_CWORD]}"
    local out
    out="$(ggman __completeNoDesc --for "${cur}" 2>/dev/null)" || return
    local directive="${out##*$'\n'}"
    local items="${out%$'\n'*}"
    if [[ "${directive}" == "${out}" ]]; then
        items=""
    fi
    if [[ "${directive}" == ":0" ]]; then
        COMPREPLY=( $(compgen -f -- "${cur}") )
    else
        local IFS=$'\n'
        COMPREPLY=( $(compgen -W "${items}" -- "${cur}") )
    fi
}
complete -F __ggman_complete_repo ggcd ggcode ggcursor ggagy ggshow ggdo
`

func genBashCompletionWithShellRC(root *cobra.Command, out io.Writer) error {
	if err := root.GenBashCompletionV2(out, true); err != nil {
		return fmt.Errorf("failed to generate bash completion: %w", err)
	}
	if _, err := io.WriteString(out, bashRepoCompletion); err != nil {
		return fmt.Errorf("failed to write shellrc bash completion: %w", err)
	}
	return nil
}

const zshRepoCompletion = `
_ggman_repo()
{
    if (( CURRENT != 2 )); then
        return
    fi
    local cur="${words[2]}"
    local out directive
    out="$(ggman __complete --for "${cur}" 2>/dev/null)" || return
    local -a lines completions
    lines=("${(@f)out}")
    directive="${lines[-1]}"
    lines[-1]=()
    if [[ "${directive}" == ":0" ]]; then
        _files
        return
    fi
    local line val desc
    for line in "${lines[@]}"; do
        [[ -z "${line}" ]] && continue
        if [[ "${line}" == *$'\t'* ]]; then
            val="${line%%$'\t'*}"
            desc="${line#*$'\t'}"
            completions+=("${val//:/\\:}:${desc}")
        else
            completions+=("${line//:/\\:}")
        fi
    done
    _describe 'repository' completions
}
compdef _ggman_repo ggcd ggcode ggcursor ggagy ggshow ggdo
`

func genZshCompletionWithShellRC(root *cobra.Command, out io.Writer) error {
	var buf bytes.Buffer
	if err := root.GenZshCompletion(&buf); err != nil {
		return fmt.Errorf("failed to generate zsh completion: %w", err)
	}

	const zshFooter = "if [ \"$funcstack[1]\" = \"_ggman\" ]; then\n    _ggman\nfi"
	const zshFooterWithShellRC = zshRepoCompletion + "\nif [ \"$funcstack[1]\" = \"_ggman\" ]; then\n    case \"$service\" in\n        ggcd|ggcode|ggcursor|ggagy|ggshow|ggdo)\n            _ggman_repo\n            ;;\n        *)\n            _ggman\n            ;;\n    esac\nfi"

	script := buf.String()
	script = strings.Replace(script, "#compdef ggman\n", "#compdef ggman ggcd ggcode ggcursor ggagy ggshow ggdo\n", 1)
	if strings.Contains(script, zshFooter) {
		script = strings.Replace(script, zshFooter, zshFooterWithShellRC, 1)
	} else {
		script += zshRepoCompletion
	}

	if _, err := io.WriteString(out, script); err != nil {
		return fmt.Errorf("failed to write zsh completion: %w", err)
	}
	return nil
}

// completeForEnv adapts [env.Env.CompletePattern] to Cobra's completion return types.
func completeForEnv(ctx context.Context, environment *env.Env, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	items, isLocal := environment.CompletePattern(ctx, toComplete)
	if isLocal {
		return nil, cobra.ShellCompDirectiveDefault
	}

	completions := make([]cobra.Completion, 0, len(items))
	for _, item := range items {
		if item.Description != "" {
			completions = append(completions, cobra.CompletionWithDesc(item.Value, item.Description))
		} else {
			completions = append(completions, item.Value)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}
