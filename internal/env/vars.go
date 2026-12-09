package env

//spellchecker:words reflect strings pkglib reflectx
import (
	"os"
	"reflect"
	"strings"

	"go.tkw01536.de/pkglib/reflectx"
)

//spellchecker:words ggman GGROOT GGNORM PATHEXT

// DefaultPATHEXT is the default semicolon-separated list of executable extensions used on Windows
// when the PATHEXT environment variable is unset or empty.
const DefaultPATHEXT = ".COM;.EXE;.BAT;.CMD"

// Variables represents the values of specific environment variables.
// Unset variables are represented as the empty string.
//
// This object is used to prevent code in ggman to access the environment directly, which is difficult to test.
// Instead access goes through this layer of indirection which can be mocked during testing.
//
// The env struct-tag indicates which environment variable the value corresponds to.
type Variables struct {
	// HOME is the path to the users' home directory
	// This is typically stored in the 'HOME' variable on unix-like systems.
	HOME string

	// other environment variables
	PATH    string `env:"PATH"`
	PATHEXT string `env:"PATHEXT"`
	GGROOT  string `env:"GGROOT"`
	CANFILE string `env:"GGMAN_CANFILE"`
	GGNORM  string `env:"GGNORM"`
}

// PathExts returns the normalized executable extensions from PATHEXT,
// falling back to [DefaultPATHEXT] if PATHEXT is empty or contains no valid extensions.
func (v Variables) PathExts() []string {
	raw := v.PATHEXT
	if raw == "" {
		raw = DefaultPATHEXT
	}

	var exts []string
	for ext := range strings.SplitSeq(raw, ";") {
		if ext == "" {
			continue
		}
		if ext[0] != '.' {
			ext = "." + ext
		}
		exts = append(exts, ext)
	}
	if len(exts) == 0 {
		return Variables{PATHEXT: DefaultPATHEXT}.PathExts()
	}
	return exts
}

// variableEnvNames holds a mapping from reflect-field-indexes in Variables to os.GetEnv() names.
var variablesEnvNames map[int]string

// initialize variablesEnvNames.
func init() {
	tVariables := reflect.TypeFor[Variables]()
	variablesEnvNames = make(map[int]string, tVariables.NumField())

	for field, index := range reflectx.IterFields(tVariables) {
		env, ok := field.Tag.Lookup("env")
		if !ok {
			continue
		}
		variablesEnvNames[index] = env
	}
}

// ReadVariables reads Variables from the operating system.
func ReadVariables() (v Variables) {
	// assign the os.Getenv() values
	rV := reflect.ValueOf(&v).Elem()
	for i, env := range variablesEnvNames {
		rV.Field(i).SetString(os.Getenv(env))
	}

	// set the HOME variable
	// errors result in an empty home
	v.HOME, _ = os.UserHomeDir()

	// default PATHEXT when unset
	if v.PATHEXT == "" {
		v.PATHEXT = DefaultPATHEXT
	}

	return
}
