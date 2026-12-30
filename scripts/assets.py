# SPDX-License-Identifier: Apache-2.0
"""Package and inspect the provider assets, including a clean OpenTofu install."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile

provider = "terraform-provider-alertboard"
address = "registry.opentofu.org/ostendorf-cloud/alertboard"
platforms = ("linux_amd64", "linux_arm64", "darwin_amd64", "darwin_arm64")
manifest = b'{"version":1,"metadata":{"protocol_versions":["6.0"]}}\n'


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def install(directory, archives, version):
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        mirror = root / "mirror" / address
        mirror.mkdir(parents=True)
        for archive in archives:
            shutil.copyfile(directory / archive, mirror / archive)
        config = root / "tofurc"
        config.write_text(f'''provider_installation {{
  filesystem_mirror {{
    path = "{root}/mirror"
    include = ["{address}"]
  }}
  direct {{
    exclude = ["{address}"]
  }}
}}
''')
        example = Path("examples/provider/provider.tf").read_text()
        (root / "main.tf").write_text(example.replace("= 0.1.0", "= " + version))

        def tofu(*args):
            return subprocess.check_output(
                ["tofu", *args], cwd=root,
                env={"PATH": os.environ["PATH"], "HOME": temp, "TF_CLI_CONFIG_FILE": str(config)},
            )

        tofu("init", "-backend=false", "-input=false")
        lock = (root / ".terraform.lock.hcl").read_text()
        require(f'provider "{address}"' in lock and
                re.search(r'version\s*=\s*"' + re.escape(version) + '"', lock), "wrong lock")
        schemas = json.loads(tofu("providers", "schema", "-json"))["provider_schemas"]
        expected = {"alertboard_source", "alertboard_heartbeat", "alertboard_channel"}
        for kind in ("resource_schemas", "data_source_schemas"):
            require(set(schemas[address][kind]) == expected, kind)
        print("Installed", address, version, "and verified all six schemas")


def main(action, tag, path):
    require(re.fullmatch(r"v\d+\.\d+\.\d+", tag), "expected a stable tag")
    version = tag[1:]
    directory = Path(path)
    prefix = f"{provider}_{version}_"
    archives = [prefix + platform + ".zip" for platform in platforms]
    metadata = prefix + "manifest.json"
    sums = prefix + "SHA256SUMS"
    files = archives + [metadata]
    if action == "pack":
        directory.mkdir()
        for archive in archives:
            shutil.copyfile(Path(os.getenv("BUILD_DIST", "dist")) / archive, directory / archive)
        (directory / metadata).write_bytes(manifest)
    else:
        require(action == "verify", "unknown action")
        expected = files + [sums, sums + ".sig", sums + ".sigstore.json"]
        require(sorted(p.name for p in directory.iterdir()) == sorted(expected), "wrong asset set")
    require((directory / metadata).read_bytes() == manifest, "wrong protocol manifest")
    checksums = ""
    for name in sorted(files):
        asset = directory / name
        digest = hashlib.sha256(asset.read_bytes()).hexdigest()
        checksums += f"{digest}  {name}\n"
    if action == "pack":
        (directory / sums).write_text(checksums)
    require((directory / sums).read_bytes() == checksums.encode(), "checksum mismatch")
    for archive in archives:
        binary = provider + "_" + tag
        with zipfile.ZipFile(directory / archive) as package:
            require(sorted(package.namelist()) == ["LICENSE", binary], archive)
            require(package.read("LICENSE") == Path("LICENSE").read_bytes(), "wrong license")
            info = package.getinfo(binary)
            require(info.external_attr >> 16 & 0o111 and not package.testzip(), "invalid ZIP")
            print(archive, (directory / archive).stat().st_size, info.file_size)
    if action == "verify":
        install(directory, archives, version)


if __name__ == "__main__":
    main(*sys.argv[1:])
