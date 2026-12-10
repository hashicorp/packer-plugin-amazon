# Latest Release

Please refer to [releases](https://github.com/hashicorp/packer-plugin-amazon/releases) for the latest CHANGELOG information.
---
## Unreleased

## ✨ Features
- **AMI shared tags** – Support `ec2:SharedTag/`-prefixed keys in `tags`. These tags are now applied only to the AMI, not its snapshots, so AMI tag sharing no longer fails with `InvalidParameterValue`. ([#740](https://github.com/hashicorp/packer-plugin-amazon/pull/740))

---
## 1.8.4 (November 2, 2026)

## ✨ Features
- **Custom Session Manager documents** – Add `ssm_document` to use a custom port-forwarding document when `ssh_interface` is `session_manager`. ([#718](https://github.com/hashicorp/packer-plugin-amazon/pull/718))
- **Session Manager reconnection after reboot** – Add opt-in `session_manager_reconnect_on_reboot` to restart the port-forwarding session when the instance's SSM agent disconnects. Requires `ssm:GetConnectionStatus` permission and defaults to `false`. ([#719](https://github.com/hashicorp/packer-plugin-amazon/pull/719))
- **IPv6 instance metadata endpoint** – Add `http_protocol_ipv6` support in `metadata_options` for on-demand and Spot instances. ([#709](https://github.com/hashicorp/packer-plugin-amazon/pull/709))

## 🐛 Bug Fixes
- **Updated EBS performance limits** – Allow gp3 volumes with up to **80,000 IOPS** and **2,000 MiB/s throughput**, and io2 volumes with up to **256,000 IOPS**. Update validation and documentation for the supported limits. ([#723](https://github.com/hashicorp/packer-plugin-amazon/pull/723))

## 📦 Dependencies
- Bump `github.com/hashicorp/packer-plugin-sdk` from **0.6.11 → 0.6.13** and `github.com/hashicorp/hcl/v2` from **v2.24.0 → v2.25.0**. ([#713](https://github.com/hashicorp/packer-plugin-amazon/pull/713))
- Update the Go requirement from **1.26.8 → 1.26.10** and refresh dependencies, including `golang.org/x/crypto` to **v0.58.0**. ([#722](https://github.com/hashicorp/packer-plugin-amazon/pull/722))
- Bump `github.com/go-jose/go-jose/v4` from **v4.1.4 → v4.1.7** and `golang.org/x/net` from **v0.58.0 → v0.62.0**.

## 🧹 Maintenance
- Refresh acceptance-test base images and test configuration. ([#716](https://github.com/hashicorp/packer-plugin-amazon/pull/716))
- Add/update copyright headers. ([#721](https://github.com/hashicorp/packer-plugin-amazon/pull/721))

---
## 1.8.3 (OCT 7, 2026)

## ✨ Features
- **Nested virtualization** – Add `enable_nested_virtualization` support for the EBS builder, with validation for supported instance families. ([#679](https://github.com/hashicorp/packer-plugin-amazon/pull/679))

## 🐛 Bug Fixes
- **Fix IAM instance profile propagation checks** – Use the configured instance type and resolved subnet during the propagation dry-run, avoiding unrelated failures for ARM64 AMIs and accounts without a default VPC. Ensure the temporary role is detached during cleanup even if the check fails. ([#700](https://github.com/hashicorp/packer-plugin-amazon/pull/700))
- **Honor dedicated host placement** – Pass the configured `host_id` to instance launches in the EBS surrogate, EBS volume, and instance builders. ([#559](https://github.com/hashicorp/packer-plugin-amazon/pull/559))

## 📦 Dependencies
- Bump `github.com/hashicorp/packer-plugin-sdk` from **0.6.10 → 0.6.11**. ([#705](https://github.com/hashicorp/packer-plugin-amazon/pull/705))
- Bump `github.com/aws/aws-sdk-go-v2/service/ec2` from **v1.218.0 → v1.307.0** for nested virtualization support. ([#679](https://github.com/hashicorp/packer-plugin-amazon/pull/679))
- Update OpenTelemetry and gRPC dependencies, including OpenTelemetry to **v1.45.0**, gRPC to **v1.83.2**, and `github.com/go-logr/logr` to **v1.4.4**. ([#698](https://github.com/hashicorp/packer-plugin-amazon/pull/698), [#705](https://github.com/hashicorp/packer-plugin-amazon/pull/705), [#710](https://github.com/hashicorp/packer-plugin-amazon/pull/710))
- Update the Go requirement to **1.26.8** and refresh transitive dependencies, including `golang.org/x/crypto` to **v0.57.0** and `golang.org/x/net` to **v0.58.0**. ([#705](https://github.com/hashicorp/packer-plugin-amazon/pull/705))

## 🧹 Maintenance
- Pin GitHub Actions to commit references. ([#697](https://github.com/hashicorp/packer-plugin-amazon/pull/697))
- Suppress the false positive for **GO-2026-5932** in release security scans. ([#693](https://github.com/hashicorp/packer-plugin-amazon/pull/693))
- Add/update copyright headers. ([#706](https://github.com/hashicorp/packer-plugin-amazon/pull/706))

---
## 1.8.2 (July 14, 2026)

## 📦 Dependencies
- Bump `github.com/hashicorp/packer-plugin-sdk` from **0.6.9 → 0.6.10** – by @dependabot ([#689](https://github.com/hashicorp/packer-plugin-amazon/pull/689))
- Bump `golang.org/x/crypto` to **v0.54.0** – security and performance improvements ([#692](https://github.com/hashicorp/packer-plugin-amazon/pull/692))

## 🧹 Maintenance
- **Add/Update Copyright Headers** – by @hashicorp-copywrite ([#677](https://github.com/hashicorp/packer-plugin-amazon/pull/677))

---
## 1.8.1 (May 25, 2026)

## 🐛 Bug Fixes
- **Fix ShouldRetry callbacks not receiving error from retry framework** – Several `ShouldRetry` callbacks had unnamed parameters, causing retries to fail for transient AWS API errors such as `InvalidAMIID.NotFound` and `InvalidSnapshot.NotFound`. ([#662](https://github.com/hashicorp/packer-plugin-amazon/pull/662))
- **Fix instance profile propagation handling** – Improved IAM instance profile propagation to avoid race conditions during instance launch. ([#639](https://github.com/hashicorp/packer-plugin-amazon/pull/639))
- **Fix IPv6 support** – Corrected IPv6 handling in `run_config`, SSH config, and security group steps to properly support IPv6-only configurations. ([#647](https://github.com/hashicorp/packer-plugin-amazon/pull/647))

## 📦 Dependencies
- Bump `github.com/hashicorp/packer-plugin-sdk` from **0.6.5 → 0.6.8**
- Bump `github.com/go-jose/go-jose/v4` to **v4.1.4**
- Bump `golang.org/x/crypto` from **v0.43.0 → v0.52.0** – security fixes (OSV: GO-2026-5005 et al.)
- Bump `golang.org/x/net` from **v0.46.0 → v0.55.0** – security fixes (OSV: GO-2026-4918 et al.)

---
## 1.8.0 (November 19, 2025)

## ✨ Features
- **Upgrade Builder Ebs to AWS SDK v2** – by @kp2099 ([#618](https://github.com/hashicorp/packer-plugin-amazon/pull/618))  
  Modernizes the Ebs Builder by migrating to AWS SDK v2.

---

## 1.7.1 (November 13, 2025)

## 🐛 Bug Fixes
- **SSM Session Manager Config Bug Fix** – by @kp2099 ([#629](https://github.com/hashicorp/packer-plugin-amazon/pull/629))

---
## 1.7.0 (November 11, 2025)

## ✨ Features
- **Upgrade Builder Ebs Surrogate to AWS SDK v2** – by @kp2099 ([#606](https://github.com/hashicorp/packer-plugin-amazon/pull/606))  
  Modernizes the Ebs Surrogate Builder by migrating to AWS SDK v2.


---
## 1.6.0 (October 21, 2025)

## ✨ Features
- **Upgrade Builder Ebs Volume to AWS SDK v2** – by @kp2099 ([#578](https://github.com/hashicorp/packer-plugin-amazon/pull/578))  
  Modernizes the Ebs Volume Builder by migrating to AWS SDK v2.

---

## 📦 Dependencies
- **Bump `github.com/hashicorp/packer-plugin-sdk`** from **0.6.3 → 0.6.4** – by @dependabot ([#622](https://github.com/hashicorp/packer-plugin-amazon/pull/622))

---
## 1.5.0 (September 22, 2025)

## ✨ Features
- **IPv6 Support** – by @siriusfreak ([#544](https://github.com/hashicorp/packer-plugin-amazon/pull/544))  
  Adds support for IPv6-only configurations, expanding networking compatibility.
- **Upgrade AMI Import Post-Processor to AWS SDK v2** – by @kp2099 ([#573](https://github.com/hashicorp/packer-plugin-amazon/pull/573))  
    Modernizes the AMI import post-processor by migrating to AWS SDK v2.

---

## 🐛 Bug Fixes
- **Remove `KmsKeyId` from device details in AMI creation** – by @drrk ([#589](https://github.com/hashicorp/packer-plugin-amazon/pull/589))  
  Eliminates the unnecessary `KmsKeyId` field in `step_create_ami` to prevent misconfigurations.

- **Fix `UserAgentProducts` handling** – by @kp2099 ([#600](https://github.com/hashicorp/packer-plugin-amazon/pull/600))  
  Corrects construction of `UserAgentProducts` when building AWS requests.

- **Acceptance test fix: `EbsCopyRegionEncryptedBootWithDeprecation`** – by @kp2099 ([#609](https://github.com/hashicorp/packer-plugin-amazon/pull/609))  
  Ensures stable and accurate results in the EBS encrypted boot with deprecation acceptance test.

---

## 🛠 Improvements
- **Acceptance Test Notifications** – by @kp2099 ([#613](https://github.com/hashicorp/packer-plugin-amazon/pull/613))  
  Adds notifications for failed acceptance tests to improve visibility.

---

## 📦 Dependencies
- **Bump `github.com/hashicorp/packer-plugin-sdk`** from **0.6.2 → 0.6.3** – by @dependabot ([#601](https://github.com/hashicorp/packer-plugin-amazon/pull/601))
- **Bump `github.com/ulikunitz/xz`** from **0.5.10 → 0.5.15** – by @kp2099 ([#607](https://github.com/hashicorp/packer-plugin-amazon/pull/607))

## 1.4.0 (August 27, 2025)
### AWS SDK V2 UPGRADES:

* Datasource: Secretsmanager Aws Sdk v2 upgrade by @kp2099 in https://github.com/hashicorp/packer-plugin-amazon/pull/569
* Datasource: Parameterstore Aws Sdk v2 upgrade by @kp2099 in https://github.com/hashicorp/packer-plugin-amazon/pull/562

### OTHER CHANGES:
* [COMPLIANCE] Add Copyright and License Headers by @hashicorp-copywrite[bot] in https://github.com/hashicorp/packer-plugin-amazon/pull/590

## 1.3.10 (August 6, 2025)
### IMPROVEMENTS:

* Updated plugin release process: Plugin binaries are now published on the HashiCorp official [release site](https://releases.hashicorp.com/packer-plugin-amazon), ensuring a secure and standardized delivery pipeline.
* Imds support for Amazon AMI-Import Post Processor [GH-577](https://github.com/hashicorp/packer-plugin-amazon/pull/577)
* Fixing typos in the documentation for ebs volume builder [GH-576](https://github.com/hashicorp/packer-plugin-amazon/pull/576)

### NOTES:
* **Binary Distribution Update**: To streamline our release process and align with other HashiCorp tools, all 
  release binaries will now be published exclusively to the official HashiCorp [release](https://releases.hashicorp.com/packer-plugin-amazon) site. We will no longer attach release assets to GitHub Releases. Any scripts or automation 
  that rely on the old location will need to be updated. For more information, see our post [here](https://discuss.hashicorp.com/t/important-update-official-packer-plugin-distribution-moving-to-releases-hashicorp-com/75972).

## 1.0.5 (December 22, 2021)

### IMPROVEMENTS
* builder/chroot: Add support for i386 and x86_64_mac architectures. [GH-154]
* builder/ebssurrogate: Add support for i386 and x86_64_mac architectures.
    [GH-154]

## 1.0.4 (October 27, 2021)

### BUG FIXES:
* Fix invalid KMS key error for multi-region keys. [GH-147]
* Fix variable interpolation for builder `run_tags`. [GH-151]

## 1.0.3 (October 19, 2021)

### BUG FIXES:
* Fix panic in GetCredentials helper. [GH-145]


## 1.0.2 (October 18, 2021)

### NOTES:
Support for the HCP Packer registry is currently in beta and requires
Packer v1.7.7 [GH-136]

### IMPROVEMENTS
* Add `SourceAMI` to HCP Packer registry image metadata. [GH-136]
* Add tag specification to supported resources to enable security tagging.
    [GH-96]
* Bump packer-plugin-sdk to v0.2.7 [GH-143]

### BUG FIXES:
* builder/ebs: Fix deprecate_at when copying to additional regions. [GH-138]
* Fix `InvalidTagKey.Malformed` tag error for spot instance builds. [GH-92]


## 1.0.1 (September 13, 2021)

### NOTES:
HCP Packer private beta support requires Packer version 1.7.5 or 1.7.6 [GH-129]

### FEATURES:
* Add HCP Packer registry image metadata to builder artifacts. [GH-129]
* Bump Packer plugin SDK to version v0.2.5 [GH-129]

## 1.0.0 (June 14, 2021)

* Bump github.com/hashicorp/packer-plugin-sdk from 0.1.0 to v0.2.3 [GH-89]
* Add packer and packer-plugin-amazon version to the User-Agent header [GH-82]
* Add support for fleet_tags / fleet_tag [GH-83]
* Bump github.com/aws/aws-sdk-go from 1.38.24 to 1.38.25 [GH-72]

## 0.0.1 (March 23, 2021)

* Amazon Plugin break out from Packer core. Changes prior to break out can be found in [Packer's CHANGELOG](https://github.com/hashicorp/packer/blob/master/CHANGELOG.md)
