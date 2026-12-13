# Pocket

Pocket is a Go workflow library. A node prepares input, executes the work,
then applies results and selects the next step. Preserve the separation
between store reads in Prep and writes in Post.

Use [the framework reference](docs/framework-reference.md) for lifecycle
contracts, store interfaces, concurrency, error handling, and code examples.
See [the node reference](docs/NODE_REFERENCE.md) for node types and
[the Go style guide](docs/GO_STYLE_GUIDE.md) for package conventions.

## Contributing

When contributing:
1. Maintain the Prep/Exec/Post pattern
2. Keep the API simple and idiomatic
3. Add tests for new features
4. Update documentation
5. Follow Go best practices
