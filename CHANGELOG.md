# katbyte's fork

Releases of [katbyte/smartctl_exporter](https://github.com/katbyte/smartctl_exporter), tagged `v<upstream version>-kt.<n>`. Each is upstream's master of the day plus the changes listed. "Ours" was written here; "upstream pull" is an open upstream pull request copied in before they merged it.

## [0.15.0-kt.7.1](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.7.1) / 2026-12-16

* [BUGFIX] Ours: a sleeping disk is asked once per `--smartctl.interval`, not at every scrape, and no longer logs "device not found" [0afd3fe](https://github.com/katbyte/smartctl_exporter/commit/0afd3fe)

## [0.15.0-kt.7](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.7) / 2026-12-15

Upstream's master of 2026-12-09 ([e044d2c](https://github.com/prometheus-community/smartctl_exporter/commit/e044d2c)) merged in by [#19](https://github.com/katbyte/smartctl_exporter/pull/19): build files only.

* [FEATURE] Ours: Seagate FARM log, with `--smartctl.farm-log` [#29](https://github.com/katbyte/smartctl_exporter/pull/29)
* [FEATURE] Ours: `smartctl_device_zoned_info` shows a zoned (SMR) disk [#30](https://github.com/katbyte/smartctl_exporter/pull/30)
* [BUGFIX] Ours: `smartctl_device_erc_seconds` (TLER) is now fed [#28](https://github.com/katbyte/smartctl_exporter/pull/28)
* [CHANGE] Ours: SATA link events and SAS background scan named as upstream [422](https://github.com/prometheus-community/smartctl_exporter/pull/422) and upstream [421](https://github.com/prometheus-community/smartctl_exporter/pull/421) name them; repeats no longer fail the scrape [#27](https://github.com/katbyte/smartctl_exporter/pull/27)
* [FEATURE] Ours: `smartctl_device_state_code`, a disk's power state code; turn on with `--smartctl.device-state-code` [#31](https://github.com/katbyte/smartctl_exporter/pull/31)
* [FEATURE] Ours: `--smartctl.prevent-reads-when` leaves a disk alone at a given power state code [#31](https://github.com/katbyte/smartctl_exporter/pull/31)

## [0.15.0-kt.6](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.6) / 2026-10-27

* [FEATURE] Ours: `--smartctl.device-exclude-model` [#17](https://github.com/katbyte/smartctl_exporter/pull/17)

## [0.15.0-kt.5](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.5) / 2026-10-27

* [FEATURE] Ours: SATA temperature extremes, link events and device statistics [#16](https://github.com/katbyte/smartctl_exporter/pull/16)

## [0.15.0-kt.4](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.4) / 2026-10-27

* [BUGFIX] Ours: a SAS disk keeps its current temperature [#15](https://github.com/katbyte/smartctl_exporter/pull/15)

## [0.15.0-kt.3](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.3) / 2026-10-26

* [FEATURE] Ours: SAS command counts, temperature highs and lows, rated cycles, error corrections, background scans and long self-test time [#14](https://github.com/katbyte/smartctl_exporter/pull/14)
* [BUGFIX] Ours: a missing capacity is left off [#13](https://github.com/katbyte/smartctl_exporter/pull/13)

## [0.15.0-kt.2](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.2) / 2026-10-26

* [FEATURE] Ours: NVMe busy time, command counts, temperature sensors and namespace use [#6](https://github.com/katbyte/smartctl_exporter/pull/6)
* [FEATURE] Ours: NVMe unsafe shutdowns and time over temperature [#11](https://github.com/katbyte/smartctl_exporter/pull/11)
* [FEATURE] Ours: SAS head parks, link speed and link errors [#8](https://github.com/katbyte/smartctl_exporter/pull/8)
* [BUGFIX] Ours: a disk is kept when one of its logs fails [#12](https://github.com/katbyte/smartctl_exporter/pull/12)
* [BUGFIX] Ours: a missing block size is left off [#10](https://github.com/katbyte/smartctl_exporter/pull/10)
* [BUGFIX] Ours: Mac disk names [#7](https://github.com/katbyte/smartctl_exporter/pull/7)
* [BUGFIX] Ours: every carried reading is declared, and checked against each saved disk [#9](https://github.com/katbyte/smartctl_exporter/pull/9)

## [0.15.0-kt.1](https://github.com/katbyte/smartctl_exporter/releases/tag/v0.15.0-kt.1) / 2026-10-21

First release, on upstream's master of 2026-10-14 ([952076d](https://github.com/prometheus-community/smartctl_exporter/commit/952076d)), three commits past their 0.15.0.

* [FEATURE] Upstream pull: `--smartctl.timeout` and `smartctl_device_scrape_success` [#2](https://github.com/katbyte/smartctl_exporter/pull/2), upstream [402](https://github.com/prometheus-community/smartctl_exporter/pull/402)
* [BUGFIX] Upstream pull: missing SCSI readings declared [#3](https://github.com/katbyte/smartctl_exporter/pull/3), upstream [397](https://github.com/prometheus-community/smartctl_exporter/pull/397)
* [FEATURE] Upstream pull: NVMe backup failed [#4](https://github.com/katbyte/smartctl_exporter/pull/4), upstream [293](https://github.com/prometheus-community/smartctl_exporter/pull/293)
* [FEATURE] Upstream pull: self-tests [#5](https://github.com/katbyte/smartctl_exporter/pull/5), upstream [389](https://github.com/prometheus-community/smartctl_exporter/pull/389)
* [CHANGE] Ours: release builds as a `ghcr.io/katbyte/smartctl_exporter` image, a Homebrew formula and a release page [#1](https://github.com/katbyte/smartctl_exporter/pull/1)

# Upstream

## 0.15.0 / 2026-09-01

* [FEATURE] Gather additional temperature values #304
* [FEATURE] Add support new metrics: endurance, verify errors #306
* [ENHANCEMENT] Handle NVMe devices behind bridges #342
* [BUGFIX] Fix device label conflicts #322
* [BUGFIX] Fix some 5xx errors from metrics endpoint #329

## 0.14.0 / 2025-04-22

* [BUGFIX] `smart_status` exported if object is present #260
* [ENHANCEMENT] Added version collector metric #273
* [FEATURE] Allow to define power mode skip policy #242
* [FEATURE] Use worker pool for smartctl #204

## 0.13.0 / 2024-12-20

* [CHANGE] `slog` used for logging instead go logger #246
* [ENHANCEMENT] Added support for `megaraid` devices and device types #205 #257
* [BUGFIX] Better support for smartmontools < 7.3 #238
* [BUGFIX] Corrected NVMe read/write bytes to NVMe metrics #211

## 0.12.0 / 2024-03-03

* [CHANGE] Better SCSI/SAS support, and removing confused metrics #168
* [ENHANCEMENT] Impvoe the JSON collection script; now requires jq/yq #176
* [BUGFIX] Shell fixes for `collect-smartctl-json.sh` #178
* [BUGFIX] Various fixes to `collect_fake_json.sh` #159

## 0.11.0 / 2023-08-27

* [CHANGE] Remove redundant meta labels from SCSI metrics #154
* [CHANGE] Device `family` label now have "unknown" value if not present #154
* [ENHANCEMENT] New metric for total NVMe device capacity in bytes #154
* [ENHANCEMENT] New metric for dynamically discovered devices count #129 #147

## 0.10.0 / 2023-08-10

* [FEATURE] Add device include/exclude filters for the automatic scanning #99
* [ENHANCEMENT] Critical metrics for SCSI disks added #131
* [CHANGE] Remove duplicate smartctl_device_status metric #137
* [CHANGE] Fix reported Data bytes Read/Written on SSDs #138
* [FEATURE] Add background scanning for devices #140
* [ENHANCEMENT] Added device name to logger rc code parser #141

## 0.9.1 / 2022-11-06

* [BUGFIX] Fix runtime error: index out of range in mineVersion #93
* [BUGFIX] Fix race condition with maps and goroutines #94

## 0.9.0 / 2022-10-20

Breaking Changes:
- Now labels with device model & serial number landed only to smartctl_device meta metric
- /dev/ prefix pruned from device label for matching with node_exporter labels

* [CHANGE] Removed doubled NVMe metrics #82
* [CHANGE] Reduced number of meta labels #83
* [FEATURE] Added disk form_factor meta label #84
* [CHANGE] Pruned /dev/ prefix from device label #88
* [ENHANCEMENT] remove `os.stat` in order to fit in Windows #86
* [ENHANCEMENT] Skip vendor-specific statistics that lead to duplicate metric labels #28

## 0.8.0 / 2022-10-03

Breaking Changes:
All configuration has been moved from the config file to command line flags.

* [CHANGE] Refactor exporter config #68
* [BUGFIX] Fix smartctl command args to avoid wakeups #74
* [ENHANCEMENT] Add smartmontools to container image #51

## 0.7.0 / 2022-08-05

First prometheus-community release.

* [FEATURE] Add various new metrics #14
* [BUGFIX] Return the cached value if it's not time to scan again yet #18
* [BUGFIX] Fix exit code bit parsing #37

## 0.6.0 / 2020-10-29

* Parsing smartctl return code and collect metrics if no errors
* Parsing smartctl messages and collect metrics if no errors

## 0.5.0 / 2019-08-17

* smartctl_device: Device info
* smartctl_device_attribute: Device attributes
* smartctl_device_block_size: Device block size
* smartctl_device_capacity_blocks: Device capacity in blocks
* smartctl_device_capacity_bytes: Device capacity in bytes
* smartctl_device_interface_speed: Device interface speed, bits per second
* smartctl_device_power_cycle_count: Device power cycle count
* smartctl_device_power_on_seconds: Device power on seconds
* smartctl_device_rotation_rate: Device rotation rate
* smartctl_device_smartctl_exit_status: Exit status of smartctl on device
* smartctl_device_statistics: Device statistics
* smartctl_device_temperature: Device temperature celsius
* smartctl_version: smartctl version
