# shellcheck shell=sh
# spellchecker:words ggcd ggshow ggcode ggclone ggman ggdo ggcursor ggagy agy

# This file contains useful shell aliases by ggman. 
# The comment above says to check against sh, but this is only for IDE support. 
# In reality, it is checked against sh, bash, dash, ksh and busybox.

# gg is a function that takes a for-style ggman pattern and a command to execute.
# It first resolves the pattern, and then executes the command on the first matching repository. 
# The command is passed as the last argument, following any additional arguments.
#
# Usage: gg <pattern> <command> [args...]
ggdo () {
	if [ $# -lt 2 ]; then
		echo "Usage: gg <pattern> <command> [args...]" >&2
		return 1
	fi

	_ggman_repo="$(ggman --for "$1" ls --exit-code --one)" || {
		_ggman_rc=$?
		unset _ggman_repo
		return "$_ggman_rc"
	}
	shift

	echo "$_ggman_repo"
	"$@" "$_ggman_repo"
	_ggman_rc=$?
	unset _ggman_repo
	return "$_ggman_rc"
}

# To avoid conflicts with other aliases, don't override gg if it's already set. 
if ! command -v gg >/dev/null 2>&1; then
	alias gg=ggdo
fi

# ggcd allows 'cd'-ing into a directory given a repository name
# e.g ggcd gitforge.example/hello/world will cd into the directory where the
# 'gitforge.example/hello/world' repository is checked out.
#
# This also works with short names, e.g. "ggcd world" will cd into the first
# repository matching "world".
#
# Without arguments, cds into the root of the ggman-controlled repository in
# the current directory. Does nothing (with a non-zero exit code) if the
# current directory is not inside one.
ggcd () {
	if [ $# -eq 0 ]; then
		_ggman_repo="$(ggman here 2>/dev/null)" || {
			_ggman_rc=$?
			unset _ggman_repo
			return "$_ggman_rc"
		}
		echo "$_ggman_repo"
		cd "$_ggman_repo" || {
			_ggman_rc=$?
			unset _ggman_repo
			return "$_ggman_rc"
		}
		unset _ggman_repo
		return 0
	fi
	ggdo "$1" cd
}

# ggcode is like 'gg $1 code'
ggcode () {
	if [ $# -lt 1 ]; then
		echo "Usage: ggcode <pattern> [args...]" >&2
		return 1
	fi
	_ggman_pattern="$1"
	shift
	ggdo "$_ggman_pattern" code "$@"
	_ggman_rc=$?
	unset _ggman_pattern
	return "$_ggman_rc"
}

# ggcursor is like 'gg $1 cursor'
ggcursor () {
	if [ $# -lt 1 ]; then
		echo "Usage: ggcursor <pattern> [args...]" >&2
		return 1
	fi
	_ggman_pattern="$1"
	shift
	ggdo "$_ggman_pattern" cursor "$@"
	_ggman_rc=$?
	unset _ggman_pattern
	return "$_ggman_rc"
}

# ggagy is like 'gg $1 agy-ide'
ggagy () {
	if [ $# -lt 1 ]; then
		echo "Usage: ggagy <pattern> [args...]" >&2
		return 1
	fi
	_ggman_pattern="$1"
	shift
	ggdo "$_ggman_pattern" agy-ide "$@"
	_ggman_rc=$?
	unset _ggman_pattern
	return "$_ggman_rc"
}

# ggshow is like ggcd, except that it runs ggman show on the output
ggshow () {
	_ggman_repo="$(ggman --for "$1" ls --exit-code --one)" || {
		_ggman_rc=$?
		unset _ggman_repo
		return "$_ggman_rc"
	}
	git -C "$_ggman_repo" show --no-patch .
	_ggman_rc=$?
	unset _ggman_repo
	return "$_ggman_rc"
}

# ggclone clones a repository if it does not yet exist, and then cds into the correct directory.
ggclone () {
	if [ $# -lt 1 ]; then
		echo "Usage: ggclone [flags...] <url> [-- git-args...]" >&2
		return 1
	fi

	_ggman_url=""
	_ggman_skip=0
	_ggman_end_flags=0
	for _ggman_arg in "$@"; do
		if [ "$_ggman_skip" -eq 1 ]; then
			_ggman_skip=0
			continue
		fi
		if [ "$_ggman_end_flags" -eq 0 ]; then
			case "$_ggman_arg" in
				--) _ggman_end_flags=1; continue ;;
				-t|--to) _ggman_skip=1; continue ;;
				-*) continue ;;
			esac
		fi
		_ggman_url="$_ggman_arg"
		break
	done
	unset _ggman_arg _ggman_skip _ggman_end_flags

	if [ -z "$_ggman_url" ]; then
		unset _ggman_url
		ggman clone "$@"
		return $?
	fi

	_ggman_dest="$(ggman --no-fuzzy-filter --for "$_ggman_url" ls --one)"
	if [ "$_ggman_dest" = "" ]; then
		ggman clone "$@" || {
			_ggman_rc=$?
			unset _ggman_url _ggman_dest
			return "$_ggman_rc"
		}
		_ggman_dest="$(ggman where "$_ggman_url")" || {
			_ggman_rc=$?
			unset _ggman_url _ggman_dest
			return "$_ggman_rc"
		}
	fi
	echo "$_ggman_dest"
	cd "$_ggman_dest" || {
		_ggman_rc=$?
		unset _ggman_url _ggman_dest
		return "$_ggman_rc"
	}
	unset _ggman_url _ggman_dest
}
