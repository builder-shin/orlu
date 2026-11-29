# Enterprise

This folder contains source available enterprise code. orlu builds Team Edition only, so the closed source enterprise module is not referenced.

## Build Information

The source code in this folder is only included with builds specifying the `enterprise` or `sourceavailble` build tags.

In a development environment (when `BUILD_NUMBER` is left undefined or explicitly set to `dev`), the `sourceavailable` build tag will be set automatically and only the imports from [`local_imports.go`](local_imports.go) will apply.

## License

See the [LICENSE file](LICENSE) for license rights and limitations. See also [Mattermost Source Available License](https://docs.mattermost.com/overview/faq.html#mattermost-source-available-license) to learn more.

## Contributing

Contributions to source available enterprise code are welcome. Please see [CONTRIBUTING.md](../../CONTRIBUTING.md).
