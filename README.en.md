[Original guide](README.md)

# DeviceHub

DeviceHub is a local console for running tasks on trusted computers. A Go service dispatches jobs to workers, records their logs and collects the resulting files. A browser interface shows progress.

## Getting started

Follow [the quick start](docs/QUICKSTART.md) with a local worker first. The service entry point is [cmd/devicehub/main.go](cmd/devicehub/main.go) and the interface lives in [web](web/). Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) before adding a remote worker.

## License

DeviceHub is available under the [MIT License](LICENSE).
