# terraform-provider-alertboard

An OpenTofu provider that manages the sources, Heartbeats and Telegram channels of an [Alert Board](https://github.com/ostendorf-cloud/alert-board) organization. It imports existing ones and keeps every secret out of the state.

## Installation

Use `registry.opentofu.org/ostendorf-cloud/alertboard` at `= 0.1.0`. Before registry indexing, follow the [signed mirror instructions](docs/release.md).

## 🚀 Quick start

Set the token in the environment. It needs the scope `manage`.

```sh
export ALERTBOARD_TOKEN=abr_replace-me
export TF_VAR_source_token="abs_$(openssl rand -base64 32 | tr '+/' '-_' | tr -d '=')"
```

Put the [provider block](examples/provider/provider.tf) with your address and organization and the [source](examples/resources/alertboard_source/resource.tf) into a directory. Run `tofu init` and `tofu apply` there. A second `tofu plan` shows no change.

## 📚 Documentation

- [Provider](docs/index.md)
- Resources: [source](docs/resources/source.md), [Heartbeat](docs/resources/heartbeat.md), [channel](docs/resources/channel.md)
- Data sources: [source](docs/data-sources/source.md), [Heartbeat](docs/data-sources/heartbeat.md), [channel](docs/data-sources/channel.md)

See [Contributing](CONTRIBUTING.md) for development and tests.

## License

[Apache License 2.0](LICENSE). Two [test fixtures](NOTICE) retain [Elastic License 2.0](LICENSE.Elastic-2.0).
