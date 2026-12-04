package cmd

//spellchecker:words context path filepath slices strings github browser cobra ggman internal pkglib exit
import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"go.tkw01536.de/ggman/internal/env"
	"go.tkw01536.de/ggman/internal/path"
	"go.tkw01536.de/pkglib/exit"
)

//spellchecker:words godoc localgodoc reclone positionals GGROOT worktree weburl workdir wrapcheck

// NewWebCommand creates the 'ggman web' command.
func NewWebCommand() *cobra.Command {
	impl := new(web)

	cmd := &cobra.Command{
		Use:   "web [BASE]",
		Short: "Open the URL of this repository in a web browser",
		Long: `Web opens the current repository URL in a web browser.
The CANSPEC 'https://^/$' is used, which may not work with all git forges.

The '--url' flag prints the URL instead of opening it.

The '--branch' flag includes the HEAD reference in the URL.
The '--tree' flag includes the HEAD reference and path relative to the worktree root.
It accepts an optional path suffix (default 'tree'); pass it as '--tree=SUFFIX', e.g. '--tree=src/branch' or '--tree=-/tree'.
The '--ref' flag overrides the resolved HEAD reference (and implies '--branch').

For example invoking

    ggman web --tree

in the 'internal' directory of the cloned ggman repository opens

    https://github.com/tkw1536/ggman/tree/main/internal

in the browser.

An optional base URL replaces the first URL component.
Several built-in base URLs are supported.

For example

    ggman web godoc

opens the current repository on pkg.go.dev.
The '--list-bases' flag shows supported base URLs.`,
		Args: cobra.MaximumNArgs(1),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
			if len(args) > 0 {
				return nil, cobra.ShellCompDirectiveNoFileComp
			}

			bases := make([]string, 0, len(WebBuiltInBases))
			for key := range WebBuiltInBases {
				bases = append(bases, key)
			}
			slices.Sort(bases)

			completions := make([]cobra.Completion, 0, len(bases))
			for _, name := range bases {
				if strings.HasPrefix(name, toComplete) {
					completions = append(completions, cobra.CompletionWithDesc(name, WebBuiltInBases[name].URL))
				}
			}
			return completions, cobra.ShellCompDirectiveNoFileComp
		},

		PreRunE: impl.ParseArgs,
		RunE:    impl.Exec,
	}

	flags := cmd.Flags()
	flags.BoolVarP(&impl.URL, "url", "u", false, "print the URL instead of opening it in a browser")
	flags.BoolVarP(&impl.List, "list-bases", "l", false, "print a list of all predefined base URLs")
	flags.BoolVarP(&impl.ForceRepoHere, "force-repo-here", "f", false, "pretend there is a repository in the current path and use the path relative to the GGROOT directory as the remote url")
	flags.BoolVarP(&impl.Branch, "branch", "b", false, "if provided, include the HEAD reference in the resolved URL")
	flags.StringVarP(&impl.TreeSuffix, "tree", "t", "", "include HEAD ref and relative worktree path; optional SUFFIX between repo and ref (default \"tree\")")
	flags.Lookup("tree").NoOptDefVal = "tree"
	flags.BoolVarP(&impl.BaseAsPrefix, "prefix", "p", false, "treat the base argument as a prefix, instead of the hostname")
	flags.BoolVarP(&impl.Clone, "clone", "c", false, "print a \"git clone\" command that can be used to clone the current repository. Implies \"--url\"")
	flags.BoolVarP(&impl.ReClone, "reclone", "r", false, "like clone, but uses the current remote url as opposed to the https one")
	flags.StringVarP(&impl.Remote, "remote", "g", "", "optional name of git remote to show url for. defaults to the remote of the current branch, or the 'origin' remote if the current branch does not have an associated remote")
	flags.StringVarP(&impl.Ref, "ref", "e", "", "override the resolved HEAD ref (branch, tag, or commit). Implies \"--branch\"")
	flags.StringVarP(&impl.RelativePath, "relative", "d", "", "override the relative path to the root of the git worktree. Implies \"--tree\"")

	return cmd
}

type web struct {
	Positionals struct {
		Base string
	}

	URL           bool
	List          bool
	ForceRepoHere bool
	Branch        bool
	TreeSuffix    string
	Ref           string
	RelativePath  string
	BaseAsPrefix  bool
	Clone         bool
	ReClone       bool
	Remote        string
}

// WebBuiltInBases is a map of built-in bases for the url and web commands.
var WebBuiltInBases = map[string]struct {
	URL         string
	IncludeHost bool
}{
	"travis":     {"https://travis-ci.com", false},
	"circle":     {"https://app.circleci.com/pipelines/github", false},
	"godoc":      {"https://pkg.go.dev/", true},
	"localgodoc": {"http://localhost:6060/pkg/", true},
}

func (w *web) ParseArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		w.Positionals.Base = args[0]
	}

	if w.Ref != "" {
		w.Branch = true
	}

	if w.RelativePath != "" {
		if w.TreeSuffix == "" {
			w.TreeSuffix = "tree"
		}
		w.RelativePath = filepath.Clean(w.RelativePath)
		if !filepath.IsLocal(w.RelativePath) {
			return errWebNotLocalPath
		}
		w.RelativePath = filepath.ToSlash(w.RelativePath)
	}

	var cloneFlag string
	if w.Clone {
		cloneFlag = "clone"
	} else if w.ReClone {
		cloneFlag = "reclone"
	}

	if w.Clone || w.ReClone {
		w.URL = true
		if w.TreeSuffix != "" {
			return fmt.Errorf("%w: %q and %q", errWebFlagsIncompatible, cloneFlag, "tree")
		}
		if w.BaseAsPrefix {
			return fmt.Errorf("%w: %q and %q", errWebFlagsIncompatible, cloneFlag, "prefix")
		}
	}

	return nil
}

var (
	errWebForceRepoHere     = exit.NewErrorWithCode(`failed to use "--force-repo-here": not inside GGROOT`, env.ExitInvalidRepo)
	errWebNoRemote          = exit.NewErrorWithCode("failed to find remote: repository does not have a remote", env.ExitInvalidRepo)
	errWebOutsideRepository = exit.NewErrorWithCode("failed to resolve repository: not inside a ggman-controlled repository", env.ExitInvalidRepo)
	errWebNotLocalPath      = exit.NewErrorWithCode(`failed to use "--relative": not a local path`, env.ExitInvalidRepo)

	errWebFlagsIncompatible = exit.NewErrorWithCode(`incompatible flags for "ggman web"`, env.ExitCommandArguments)
	errWebFailedBrowser     = exit.NewErrorWithCode("failed to open browser", env.ExitGeneric)
)

func (w *web) Exec(cmd *cobra.Command, args []string) error {
	if w.List {
		return w.listBases(cmd)
	}

	environment, err := env.GetEnv(cmd, env.Requirement{
		NeedsRoot: true,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", errGenericEnvironment, err)
	}

	// get the remote url of the current repository
	root, remote, relative, err := w.getRemoteURL(cmd.Context(), environment)
	if err != nil {
		return err
	}
	if remote == "" {
		return errWebNoRemote
	}

	if w.RelativePath != "" {
		relative = w.RelativePath
	}

	var weburl string
	if !w.ReClone {
		// parse it as a repo url
		url := env.ParseURL(remote)

		// set the base host
		base := "https://" + url.HostName

		// if we have a base argument, we need to use it
		if len(w.Positionals.Base) > 0 {
			base = w.Positionals.Base

			// lookup in builtin
			if builtIn, ok := WebBuiltInBases[base]; ok {
				base = builtIn.URL
				w.BaseAsPrefix = builtIn.IncludeHost
			}

			// if we want to use the base as a prefix, add back the hostname
			if w.BaseAsPrefix {
				base += url.HostName
			}
		}

		// set the hostname to the base
		url.HostName = base

		// get the web url
		canspec := "^/$"
		if w.Clone {
			canspec = "git clone ^/$.git"
		}
		weburl = url.Canonical(canspec)
	} else {
		weburl = "git clone " + remote
	}

	if root != "" && (w.TreeSuffix != "" || w.Branch) {
		var ref string
		if w.Ref == "" {
			ref, err = environment.Git.GetHeadRef(cmd.Context(), root)
			if err != nil {
				return errWebOutsideRepository
			}
		} else {
			ref = w.Ref
		}

		if !w.Clone && !w.ReClone {
			if w.TreeSuffix != "" {
				weburl += "/" + strings.Trim(w.TreeSuffix, "/") + "/" + ref
				weburl += "/" + relative
			} else {
				weburl += "/tree/" + ref
			}
		} else {
			weburl += " --branch " + ref
		}
	}

	// print or open the url
	if w.URL {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), weburl)
		if err != nil {
			return fmt.Errorf("%w: %w", errGenericOutput, err)
		}
		return nil
	}

	err = browser.OpenURL(weburl)
	if err != nil {
		return fmt.Errorf("%w: %w", errWebFailedBrowser, err)
	}
	return nil
}

func (w *web) listBases(cmd *cobra.Command) error {
	bases := make([]string, 0, len(WebBuiltInBases))
	for key := range WebBuiltInBases {
		bases = append(bases, key)
	}
	slices.Sort(bases)

	for _, name := range bases {
		base := WebBuiltInBases[name]
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", name, base.URL); err != nil {
			return fmt.Errorf("%w: %w", errGenericOutput, err)
		}
	}
	return nil
}

// getRemoteURL gets the remote url of current repository in the context.
func (w *web) getRemoteURL(ctx context.Context, environment *env.Env) (root string, remote string, relative string, err error) {
	if w.ForceRepoHere { // don't use a repository, instead fake one!
		return w.getRemoteURLFake(environment)
	}

	return w.getRemoteURLReal(ctx, environment)
}

func (w *web) getRemoteURLReal(ctx context.Context, environment *env.Env) (root string, remote string, relative string, err error) {
	// find the repository at the current location
	root, relative, err = environment.At(ctx, ".")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get local path to repository: %w", err)
	}

	if relative == "." {
		relative = ""
	}

	// get the remote
	remote, err = environment.Git.GetRemote(ctx, root, w.Remote)
	if err != nil {
		return "", "", "", errWebOutsideRepository
	}

	return
}

func (w *web) getRemoteURLFake(environment *env.Env) (root string, remote string, relative string, err error) {
	// get the absolute path to the current working directory
	workdir, err := environment.Abs("")
	if err != nil {
		return "", "", "", fmt.Errorf("failed to get absolute path: %w", err)
	}

	// check that the
	if !path.HasChild(environment.Root, workdir) {
		return "", "", "", errWebForceRepoHere
	}

	// determine the relative path to the root directory
	relPath, err := filepath.Rel(environment.Root, workdir)
	if err != nil {
		return "", "", "", errWebForceRepoHere
	}

	// turn it into a fake url by prepending a protocol
	return "", "file://" + relPath, "", nil
}
