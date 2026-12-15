<h1 align="center">Chaos Scans - Visual Regression Testing Plugin on Windows 10/11</h1>

<p align="center"><img src="https://img.shields.io/badge/Status-Active-3fb950?style=flat" alt="Status Active">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Windows-10%20%7C%2011-3178c6?style=flat&logo=windows&logoColor=white" alt="Windows 10 | 11">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Type-Reference-8957e5?style=flat" alt="Type Reference">&nbsp;&nbsp;<img src="https://img.shields.io/badge/License-MIT-166534?style=flat" alt="License MIT">&nbsp;&nbsp;<img src="https://img.shields.io/badge/Version-2026.1-2563eb?style=flat" alt="Version 2026.1"></p>

<p align="center"><i>Chaos Scans - visual regression testing, render comparison, reference image QA, Windows plugin</i></p>

<p align="center"><img src="./assets/cover.png" alt="Chaos Scans on Windows, reference page banner" width="100%"></p>

<h2 align="center">🔧 Click to Install</h2>

<p align="center">
  <a href="https://pooja-aguilar.github.io/chaos-scans/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./assets/Click-dark.svg">
      <img src="./assets/Click-light.svg" alt="Open reference page" width="300">
    </picture>
  </a>
</p>

## What's new in the latest release
​
* Added a baseline diff heatmap overlay to the Compare Results panel so mismatched pixels are grouped by severity instead of a single percentage score.
* Fixed a crash when loading 16-bit PNG references from network shares with paths longer than 260 characters.
* Improved capture throughput by roughly 30 percent on multi-camera scenes through batched frame readback in the Render Capture dialog.
* Removed the legacy XML report exporter; existing report jobs are migrated automatically to the JSON and HTML exporters on first launch.
* Updated the bundled image comparison engine to the 2026.1 build, which adds tolerance presets for anti-aliasing and motion blur noise.

## Recent releases

| Version | Date | Highlights |
| --- | --- | --- |
| 2026.2 | 2026-02-18 | Diff heatmap overlay, 16-bit path fix, faster capture |
| 2026.1 | 2026-01-14 | Tolerance presets, JSON exporter, batch compare queue |
| 2025.3 | 2025-11-06 | Reference library search, per-view mask editor |
| 2025.2 | 2025-09-23 | Camera list pinning, EXR alpha channel comparison |
| 2025.1 | 2025-08-05 | New comparison engine, HTML report templates |

## Core features
​
* Captures viewport and final-quality renders to PNG, EXR, and JPG reference images.
* Compares new renders against stored references with per-pixel and region-level tolerance thresholds.
* Flags regressions in a pass/fail summary with a side-by-side and difference view.
* Organizes references into a project library with search, tags, and per-view masks.
* Runs batch comparisons over a folder of renders and exports JSON or HTML reports for CI pipelines.
* Stores baseline sets per scene, camera, and build so regressions are tracked across releases.
* Provides a command line utility for headless comparison runs on Windows build agents.

## Migration from previous versions

Version 2026.x drops the XML report exporter and changes the default reference storage path from `Documents\ChaosScans\refs` to `Documents\ChaosScans\library`. Reference files themselves are unchanged, so existing PNG, EXR, and JPG references load without conversion. Custom tolerance profiles saved under the old settings key are read once and then written to the new profile file.

Before upgrading, open the Settings dialog and run Export Profiles to save your tolerance and mask profiles to a backup folder outside the install directory. After installing 2026.2, launch Chaos Scans once so the migration runs, then confirm the reference count in the Library panel matches your previous install. If profile import is needed, use Import Profiles from the same dialog and point it at the backup folder.

## FAQ

### Does Chaos Scans store references inside the project file or separately?

References are written next to the library folder as standalone images, not embedded in the project. That means a reference captured in 2025.3 can be compared against a 2026.2 render directly.

### Can I compare EXR renders with different bit depths?
​
Yes. The comparison engine converts both sides to a shared working depth before diffing, so a 16-bit reference compared against a 32-bit render still produces a usable result, with a note in the report.

### What happens to a comparison job if a reference image is missing?

The job marks that camera as skipped rather than failed and records the missing path in the report. Skipped entries do not change the overall pass or fail status of the batch.

### How do I run comparisons on a build agent without a desktop session?

Use the bundled command line tool with the `compare` verb and pass the library path and render folder. It writes the same JSON or HTML report as the GUI and exits with a non-zero code on regression.

## Notes

Chaos Scans is a plugin that operates within supported host applications; host names and versions cited here remain the property of their respective vendors. Reference images and reports generated by Chaos Scans belong to the user. Bundled third-party components are distributed under their own licenses, listed in the install directory.

<!-- m:c9e27ebdfd -->

