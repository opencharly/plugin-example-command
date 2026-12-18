// plugin-example-command's OWN self-contained CUE schema — the SINGLE SOURCE for this plugin's
// served declaration surface (there is no schema-less plugin: every plugin ships a
// non-empty schema over Describe).
//
// SELF-CONTAINED and PACKAGE-LESS: it references no base def and carries no package
// clause, so it compiles STANDALONE — the property the SDK's serve-side compile needs
// and the property that lets the host splice `base ++ plugin` at the load gate
// (registerPluginUnitSchema); a self-contained schema that will not splice is a LOUD
// load failure.
//
// NO TYPED plugin_input: the plugin's authored input is its pass-through CLI grammar,
// so nothing in its Go imports the generated projection. The projection still exists
// (params/cue_types_gen.go, produced by the canonical `schemaparams.Generate` that
// `charly candy params` runs) and `charly candy params --check` keeps it current;
// this schema is also the SERVED declaration surface over Describe.
//
// It DOCUMENTS the `subcommand: examplecommand` contract (the `run` row `#RunInput{config}` carrying `{args: [...]}`).
#ExampleCommandPlugin: {
	// The command word the plugin serves.
	command: "examplecommand"

	// What the command does, in one line (the public-docs surface).
	contract: string & !=""

}
