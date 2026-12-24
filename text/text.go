// Package text contains the text strings for xo/ox.
package text

var (
	// ErrorMessage is the 'error: ' message.
	ErrorMessage = "error: %v\n"
	// SuggestionErrorMessage is the suggestion error message.
	SuggestionErrorMessage = `%s %q for %q`
	// SuggestionErrorDetails is the suggestion error details.
	SuggestionErrorDetails = "\nDid you mean this?\n  %s\n\n"
	// CommandFlagsSpec is the spec for command flags.
	CommandFlagsSpec = `[flags]`
	// CommandSubSpec is the spec for sub command names.
	CommandSubSpec = `[command]`
	// CommandArgsSpec is the spec for command args.
	CommandArgsSpec = `[args]`
	// CommandArgValuesSpec is the spec for the allowed values of command
	// args, which it takes joined with `|`.
	CommandArgValuesSpec = `[%s]`
	// CommandArgsMore is added to [CommandArgValuesSpec] when a command
	// takes more than one arg, and to the name of a variadic positional
	// argument.
	CommandArgsMore = `...`
	// CommandArgSpec is the spec for a required positional argument, which
	// it takes by name.
	CommandArgSpec = `%s`
	// CommandArgOptionalSpec is the spec for an optional positional
	// argument, which it takes by name.
	CommandArgOptionalSpec = `[%s]`
	// FlagSpecSpacer is the spacer between the flag and the displayed flag
	// spec.
	FlagSpecSpacer = ` `
	// FlagNegatedSpec is the spec before the name of a bool flag with a
	// negated form, which it takes by the prefix, such as `[no-]` in
	// `--[no-]debug`.
	FlagNegatedSpec = `[%s-]`
	// FlagDeprecated is the warning for a deprecated flag or alias that the
	// command line uses.
	FlagDeprecated = "warning: %s is deprecated\n"
	// FlagDefault is the flag `(default: ...)` text.
	FlagDefault = `(default: %s)`
	// FlagRequired is the flag `(required)` text, which help writes in place
	// of the default of a required flag.
	FlagRequired = `(required)`
	// FlagRepeatable is the flag `(repeatable)` text, which help writes after
	// the usage of a slice, an array or a map flag that has no spec of its
	// own. When it is empty, help does not write it.
	FlagRepeatable = `(repeatable)`
	// ValueInvalid is the text of the error of a value that is not a number
	// or a bool, with the value and the type of the flag.
	ValueInvalid = `%q is not a valid %s`
	// ValueOutOfRange is the text of the error of a number that its type
	// cannot hold, with the value and the type of the flag.
	ValueOutOfRange = `%q is out of range for %s`

	// Usage is the `Usage:` section name.
	Usage = `Usage`
	// Arguments is the `Arguments:` section name.
	Arguments = `Arguments`
	// Aliases is the `Aliases:` section name.
	Aliases = `Aliases`
	// Examples is the `Examples:` section name.
	Examples = `Examples`
	// Commands is the `Available Commands:` section name.
	Commands = `Available Commands`
	// GlobalFlags is the `Global Flags:` section name.
	GlobalFlags = `Global Flags`
	// Flags is the `Flags:` section name.
	Flags = `Flags`

	// VersionCommandName is the `version` command name.
	VersionCommandName = `version`
	// VersionCommandUsage is the `version` command description.
	VersionCommandUsage = `show %s version information`
	// VersionCommandBanner is the `version` command banner.
	VersionCommandBanner = `Show %s version information.`
	// VersionFlagName is the `--version` flag name.
	VersionFlagName = `version`
	// VersionFlagUsage is the `--version` flag description.
	VersionFlagUsage = `show version, then exit`
	// VersionFlagShort is the `--version` short flag name.
	VersionFlagShort = `v`

	// HelpCommandName is the `help` command name.
	HelpCommandName = `help`
	// HelpCommandUsage is the `help` command description.
	HelpCommandUsage = `show help for any command`
	// HelpCommandBanner is the `help` command banner.
	HelpCommandBanner = "Help provides help for any %[1]s command.\n\nSimply type %[1]s help [path to command] for full details."
	// HelpFlagName is the `--help` flag name.
	HelpFlagName = `help`
	// HelpFlagUsage is the `--help` flag description.
	HelpFlagUsage = `show help, then exit`
	// HelpFlagShort is the `--help` short flag name.
	HelpFlagShort = `h`

	// CompCommandName is the `completion` command name.
	CompCommandName = `completion`
	// CompCommandUsage is the `completion` command description.
	CompCommandUsage = `generate completion script for %s`
	// CompCommandBanner is the `completion` command banner.
	CompCommandBanner = "Generate %s completion script for %s.\n\nSee each sub-command's help for details on using the generated completion script."
	// CompFlagName is the `--completion-script-<type>` flag name.
	CompFlagName = `completion-script-%s`
	// CompFlagUsage is the `--completion-script-<type>` flag description.
	CompFlagUsage = `generate completion script for %s`
	// CompCommandFlagNoDescriptionsName is the `completion` command
	// `no-descriptions` flag name.
	CompCommandFlagNoDescriptionsName = `no-descriptions`
	// CompCommandFlagNoDescriptionsUsage is the `completion` command
	// `no-descriptions` flag description.
	CompCommandFlagNoDescriptionsUsage = `disable completion descriptions`
	// CompCommandAnyShellDesc is the `completion` command `a specified shell`
	// description.
	CompCommandAnyShellDesc = `a specified shell`

	// DocCommandUsage is the usage of the hidden `__docs` command of
	// metadoc.
	DocCommandUsage = `write the docs of the commands`
	// DocFormatUsage is the usage of a sub command of `__docs`, such as
	// `__docs man`, which it takes with the name of the format.
	DocFormatUsage = `write the docs as %s`
	// DocDirFlagUsage is the usage of the `--dir` flag of a sub command of
	// `__docs`.
	DocDirFlagUsage = `write a file for each command in the folder`
	// DocName is the `Name` section name of the docs that metadoc writes.
	// A man page writes each section name in upper case.
	DocName = `Name`
	// DocSynopsis is the `Synopsis` section name of the docs.
	DocSynopsis = `Synopsis`
	// DocDescription is the `Description` section name of the docs.
	DocDescription = `Description`
	// DocOptions is the `Options` section name of the docs.
	DocOptions = `Options`
	// DocGlobalOptions is the `Global Options` section name of the docs,
	// which holds the flags that a command inherits from its parents.
	DocGlobalOptions = `Global Options`
	// DocCommands is the `Commands` section name of the docs.
	DocCommands = `Commands`
	// DocNotes is the `Notes` section name of the docs, which holds the
	// footer of a command.
	DocNotes = `Notes`
	// DocSeeAlso is the `See Also` section name of the docs.
	DocSeeAlso = `See Also`
	// DocAllowed is the `(allowed: ...)` text of a flag with allowed values
	// in the docs.
	DocAllowed = `(allowed: %s)`

	// GetoptUnknownShort is the message of GNU getopt for an unknown short
	// flag, with its letter. See [ox.FlagError.Getopt].
	GetoptUnknownShort = `invalid option -- '%s'`
	// GetoptUnknownLong is the message of GNU getopt for an unknown long
	// flag, with the word as the command line wrote it.
	GetoptUnknownLong = `unrecognized option '%s'`
	// GetoptMissingShort is the message of GNU getopt for a short flag with
	// no value, with its letter.
	GetoptMissingShort = `option requires an argument -- '%s'`
	// GetoptMissingLong is the message of GNU getopt for a long flag with no
	// value, with its long name.
	GetoptMissingLong = `option '%s' requires an argument`
	// GetoptUnexpected is the message of GNU getopt for a long flag that
	// takes no value and got one, with its long name.
	GetoptUnexpected = `option '%s' doesn't allow an argument`
	// GetoptAmbiguous is the message of GNU getopt for an ambiguous prefix,
	// with the word as the command line wrote it. [GetoptPossibility]
	// follows it for each long name that the prefix matches.
	GetoptAmbiguous = `option '%s' is ambiguous; possibilities:`
	// GetoptPossibility is a long name that an ambiguous prefix matches, in
	// the message of [GetoptAmbiguous].
	GetoptPossibility = ` '%s'`

	// Footer is the default footer for commands with sub commands.
	Footer = `Use "%s [command] --help" for more information about a command.`
)
