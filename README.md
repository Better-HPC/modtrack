# modtrack

ModTrack is a CLI tool for generating Software Bills of Materials (SBOMs) for HPC environments.

**This project is under early development and is still in a preliminary research phase.**

## Motivation

High-performance computing (HPC) environments typically provide users with extensive software ecosystems using Lmod.
These libraries often contain hundreds or even thousands of software packages installed using a wide range of compilers,
toolchains, and target architectures, resulting in complex and heterogeneous software environments.
Package management frameworks such as Spack and EasyBuild have helped streamline software deployment and improve
build reproducibility, however these advances have provided minimal improvement to managing software province.
Software installed within Lmod-managed environments remains largely invisible to conventional vulnerability scanning,
leaving HPC facilities vulnerable to potentially significant but poorly characterized security risks.

ModTrack addresses this gap by generating Software Bills of Materials (SBOMs) directly from Lmod module trees.
Installed packages are discovered by querying Lmod's own maintained inventory, providing an up-to-date representation
of the software environment. The resulting inventory is enriched with package metadata from optional secondary sources
and assigned unique identifiers to support vulnerability matching against vulnerability databases. ModTrack's
features include:

ModTrack's features include:

- **Dynamic discovery from Lmod.** ModTrack queries Lmod's maintained module inventory to generate an up-to-date
  representation of the installed software environment.
- **Optional Spack/EasyBuild enrichment.** When available and enabled, metadata from Spack and EasyBuild is used to
  improve package identification and enrich component metadata.
- **Metadata provenance.** Enriched metadata retains its source information, ensuring metadata fields can be traced
  back to their original source.
- **CPE/PURL identification.** Where possible, components are assigned CPE and/or PURL identifiers to support matching
  against vulnerability databases.
- **Standards-compliant output.** SBOMs are generated in CycloneDX JSON format.

## Usage

The examples below demonstrate common ModTrack workflows.
For a complete list of available options and their descriptions, see `modtrack --help`.

### Basic SBOM generation

Modtrack automatically resolves the current Lmod library and writes the resulting SBOM to a user provided destination.

```bash
# Write SBOM to file
modtrack --output sbom.json 

# Write SBOM to STDOUT
modtrack --stdout
```

By default, ModTrack uses standard environment variables to determine where software is installed (I.e., `$MODULEPATH`
`$LMOD_CMD`, and `$LMOD_DIR`). These locations can be overridden directly through command-line arguments.
Multiple module paths can be provided to scan multiple software trees in a single invocation.

```bash
modtrack \
  --module-path /opt/modules/Core:/opt/modules/Compiler \
  --lmod-cmd /opt/lmod/lmod/libexec/lmod \
  --lmod-dir /opt/lmod/lmod \
  --output sbom.json
```

### Spack support

When Spack is available, its package metadata can optionally be used to improve package identification and enrich
discovered components. Enable Spack discovery with the `--spack` flag.

```bash
modtrack --spack --output sbom.json
```

### Adding SBOM metadata

ModTrack supports adding user-provided metadata to the CycloneDX SBOM. Metadata values are defined as JSON strings and
can describe the authorship, organization, lifecycle, and system associated with the inventory.

```bash
modtrack \
  --authors '[{"name":"HPC Operations Team","email":"hpc@example.org"}]' \
  --manufacturer '{"name":"Example Research Computing Center"}' \
  --lifecycles '[{"phase":"operations"}]' \
  --output sbom.json
```

Metadata strings must conform to the corresponding CycloneDX data structures. ModTrack performs minimal validation of
user-provided metadata, so users should prevalidate their inputs or validate the generated SBOM.
