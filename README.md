# plugin-harness

The kind `harness`: an AI command-line tool that a step gives a prompt. The capability type `harness`: the AI tools
that a node works with.

## What it provides

- `kind:harness` — the command line of an AI tool, the model and the tools it uses, what it is permitted to
  do, and when a run of it has taken too long.
- `type:harness` — an entry of `need:` or `use:` that names a harness by the name of its node.

## Use it

A repository that describes such a tool declares this plugin in its `charly.yml`, unless its charly has the kind built in:

```yaml
plugin:
  harness: '@github.com/opencharly/plugin-harness:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-harness/tags). Without the
declaration, `charly box validate` answers that `argv` is no field of the kind candy.

A node then describes the tool, and a step names that node. The text of the step is what the tool is asked:

```yaml
reviewer:
  harness:
    description: Claude Code looks at the web server and answers.
    argv: [claude, --print]
    tool: [Read, Grep]
    timeout: 30m
    progress: {interval: 30s, no_improvement: 10m}

web:
  description: A web server with a start page.
  package: [nginx]
  step:
    - harness_check: the start page is readable and has no mistake
      harness: reviewer
```

`description` and `argv` are required. `argv` is a list: the program, then each argument. The tool only observes
what it works on, unless the node's `permission` says more.

A candy, a box or a deployment that works with a harness names its node:

```yaml
desk:
  description: A desk whose tools ask a reviewer.
  need:
    harness:
      reviewer: {}
```

The key is the name of the harness's node, not of its program. Under `need:`, the deployment does not start without
the harness. Under `use:`, which is written the same way, it starts without it.

Run `charly box validate` in the repository's root to check the entries.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-harness/plugin-harness/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
