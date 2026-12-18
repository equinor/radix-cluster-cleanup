![build workflow](https://github.com/equinor/radix-cluster-cleanup/actions/workflows/build-push.yml/badge.svg) [![SCM Compliance](https://scm-compliance-api.radix.equinor.com/repos/equinor/radix-cluster-cleanup/badge)](https://developer.equinor.com/governance/scm-policy/)

# Radix Cluster Cleanup

Keeps the Playground cluster tidy, stops and deletes "unused" applications.

### Configuration

The Helm chart in `charts/radix-cluster-cleanup` exposes the following values to control behavior:

| Value                        | Default                                       | Description                                                                                                                                                  |
| ---------------------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `command`                    | `list-rrs-for-stop-and-deletion-continuously` | The `rx-cleanup` subcommand to run. Use a `*-continuously` command for the deployment: `list-rrs-for-stop-continuously`, `list-rrs-for-deletion-continuously`, `list-rrs-for-stop-and-deletion-continuously` (dry run), `stop-inactive-rrs-continuously`, `delete-inactive-rrs-continuously` or `stop-and-delete-rrs-continuously`. |
| `period`                     | `60m`                                         | How long to wait between consecutive runs of the command.                                                                                                    |
| `cleanupDays`                | `su,mo,tu,we,th,fr,sa`                        | Comma-separated weekdays on which the command is active.                                                                                                     |
| `cleanupStart`               | `0:00`                                        | Time of day (local time) from which the command is active.                                                                                                   |
| `cleanupEnd`                 | `6:00`                                        | Time of day (local time) until which the command is active.                                                                                                  |
| `logLevel`                   | `INFO`                                        | Log level: `DEBUG`, `INFO`, `WARN`, `ERROR` or `FATAL`.                                                                                                      |
| `inactiveDaysBeforeStop`     | `7`                                           | Days without deployments or restarts before an application's components are scaled to zero.                                                                  |
| `inactiveDaysBeforeDeletion` | `28`                                          | Total days of inactivity (counted from last activity, not from stop) before an application is deleted.                                                       |

These values are passed to the `rx-cleanup` binary as `--log-level`, `--period`, `--cleanup-days`, `--cleanup-start`, `--cleanup-end`, `--inactive-days-before-stop` and `--inactive-days-before-deletion`.


go build -o rx-cleanup

LOG_LEVEL=DEBUG ./rx-cleanup --help


### Building and releasing

Deployment is managed by Flux, that monitors `master`  and `release` branches. 
Any commits here will trigger a pull requets in radix-flux to release the commit to their respective cluster

### Contributing

Want to contribute? Read our [contributing guidelines](./CONTRIBUTING.md)

---------

[Security notification](./SECURITY.md)
