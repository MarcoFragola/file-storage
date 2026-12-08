"""Build the portable Windows x64 download and its SHA-256 checksum."""

import argparse
import ctypes
from ctypes import wintypes
import hashlib
import io
import os
from pathlib import Path
import shutil
import struct
import subprocess
from tempfile import TemporaryDirectory
from urllib.request import urlopen
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

PROJECT = Path(__file__).resolve().parent
VERSION = "1.0.0"
RELEASE = "https://github.com/windirstat/windirstat/releases/tag/release/v2.9.3"
MOTOR = "https://github.com/windirstat/windirstat/releases/download/release/v2.9.3/WinDirStat.zip"
WDS_SOURCE = "https://codeload.github.com/windirstat/windirstat/zip/refs/tags/release/v2.9.3"
XXHASH_SOURCE = "https://codeload.github.com/Cyan4973/xxHash/zip/refs/tags/v0.8.4"
ENGINE_SHA256 = "c6925752fe688aa72115723f23dbb95a7e1c55f094a7d7f30acb5f509a38045b"
ASSETS = {
    "WinDirStat.zip": (MOTOR, "c980fee14389eb3a160415b0a07361900f3630f232501884863fec40f369a4a4"),
    "WinDirStat-fuentes.zip": (WDS_SOURCE, "cb8c3c89a53d659c5c736a667af2b21f63a95e9e614d68e95027b19fd28df410"),
    "xxHash-0.8.4.zip": (XXHASH_SOURCE, "c027c7aaa62ea2608ba233bce5beb3f73c96455a3be039dd0c485cba4e740d0c"),
}
BUNDLE = "File Storage para Windows x64.zip"

TO_USE = f"""File Storage {VERSION} · Windows x64

1. Extrae el ZIP completo.
2. En la carpeta extraída, abre File Storage.exe con doble clic.
3. Pulsa Diagnosticar. La unidad de Windows viene seleccionada.
4. Explora las carpetas, el mapa o la búsqueda. La flecha abre la carpeta en el Explorador.
5. Pulsa Duplicados y después Buscar archivos duplicados si quieres comparar contenido.
6. Vuelve a diagnosticar la misma ubicación y elige Diagnóstico anterior en Comparar.
   Pulsa Aumentos o Reducciones y entra en las carpetas para seguir cada cambio.
7. Para abrir siempre desde el escritorio, pulsa Crear acceso directo en la barra superior.
8. Antes de cerrar la pestaña, pulsa Cerrar (Quit en inglés) para salir al instante.
   Si cierras la última pestaña, espera unos segundos a que termine el ejecutable
   antes de retirar la carpeta.

El diagnóstico consulta metadatos de los archivos accesibles. Duplicados lee contenido de
candidatos del mismo tamaño. Las mediciones se guardan en el historial local sin contenido.
El motor y su licencia van incluidos. File Storage.exe es una compilación de prueba sin
firma de editor.
"""

NOTICES = """File Storage usa WinDirStat 2.9.3 como programa independiente vía sus informes CSV.
Binario x64 oficial sin modificar. Copyright WinDirStat Team. Licencia GPL-3.0-o-posterior.
Versión oficial: {release}
Archivo original: {motor}
SHA-256 del ejecutable: {sha}
Consulta WinDirStat GPL-3.0.txt y Fuentes de WinDirStat.zip en esta carpeta.

Fuentes de la versión: {source}
El paquete incluye la dependencia xxHash v0.8.4 (licencia BSD de dos cláusulas)
en contrib/xxhash. El proyecto de WinDirStat contiene sus instrucciones de compilación.
Fuente de la dependencia: {xxhash}
"""


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def asset(name, work, cache):
    url, expected = ASSETS[name]
    if cache is None:
        location = work / name
        with urlopen(url, timeout=40) as response, location.open("wb") as file:
            shutil.copyfileobj(response, file)
    else:
        location = cache / name
    actual = sha256(location.read_bytes())
    if actual != expected:
        raise ValueError(f"SHA-256 inesperado para {name}: {actual}")
    return location


def add(zip_file, name, content):
    entry = ZipInfo(name)
    entry.compress_type = ZIP_DEFLATED
    zip_file.writestr(entry, content)


def build_sources(wds_zip, xxhash_zip):
    destination = io.BytesIO()
    upstream_prefix = "windirstat-release-v2.9.3/"
    with ZipFile(wds_zip) as wds, ZipFile(xxhash_zip) as xxhash, ZipFile(destination, "w") as archive:
        for entry in wds.infolist():
            if not entry.is_dir():
                add(archive, entry.filename, wds.read(entry))
        for filename in ("xxhash.h", "xxhash.c", "LICENSE"):
            add(archive, upstream_prefix + "contrib/xxhash/" + filename,
                xxhash.read("xxHash-0.8.4/" + filename))
        license_text = wds.read(upstream_prefix + "LICENSE.md")
    return destination.getvalue(), license_text


def embed_executable_icon(executable, icon_path):
    icon = icon_path.read_bytes()
    header = icon[:6]
    reserved, kind, count = struct.unpack("<HHH", header)
    directory_end = 6 + 16 * count
    if reserved or kind != 1 or not count or directory_end > len(icon):
        raise ValueError("El archivo ICO de File Storage no es válido.")

    group = bytearray(header)
    resources = []
    for image_id in range(1, count + 1):
        entry_offset = 6 + (image_id - 1) * 16
        entry = icon[entry_offset:entry_offset + 16]
        size, offset = struct.unpack_from("<II", entry, 8)
        if not size or offset < directory_end or offset + size > len(icon):
            raise ValueError("El icono contiene una imagen incompleta.")
        resources.append((3, image_id, icon[offset:offset + size]))  # RT_ICON
        group.extend(entry[:12] + struct.pack("<H", image_id))
    resources.append((14, 1, bytes(group)))  # RT_GROUP_ICON

    kernel = ctypes.WinDLL("kernel32", use_last_error=True)
    begin = kernel.BeginUpdateResourceW
    begin.argtypes = [wintypes.LPCWSTR, wintypes.BOOL]
    begin.restype = wintypes.HANDLE
    update = kernel.UpdateResourceW
    update.argtypes = [
        wintypes.HANDLE, ctypes.c_void_p, ctypes.c_void_p,
        wintypes.WORD, ctypes.c_void_p, wintypes.DWORD,
    ]
    update.restype = wintypes.BOOL
    end = kernel.EndUpdateResourceW
    end.argtypes = [wintypes.HANDLE, wintypes.BOOL]
    end.restype = wintypes.BOOL

    handle = begin(str(executable), False)
    if not handle:
        raise ctypes.WinError(ctypes.get_last_error())
    try:
        for resource_type, resource_id, data in resources:
            buffer = ctypes.create_string_buffer(data)
            if not update(handle, resource_type, resource_id, 0, buffer, len(data)):
                raise ctypes.WinError(ctypes.get_last_error())
    except BaseException:
        end(handle, True)
        raise
    if not end(handle, False):
        raise ctypes.WinError(ctypes.get_last_error())


def package(go, cache):
    if os.name != "nt":
        raise OSError("El empaquetado con el icono del ejecutable se realiza en Windows.")
    destination = PROJECT / "Entrega" / f"Versión {VERSION}"
    with TemporaryDirectory(prefix="paquete-file-storage-") as temporary:
        work = Path(temporary)
        wds_zip = asset("WinDirStat.zip", work, cache)
        wds_source = asset("WinDirStat-fuentes.zip", work, cache)
        xxhash_source = asset("xxHash-0.8.4.zip", work, cache)
        with ZipFile(wds_zip) as official:
            engine = official.read("x64/WinDirStat.exe")
        if sha256(engine) != ENGINE_SHA256:
            raise ValueError("El ejecutable de WinDirStat no coincide con el verificado.")
        sources, license_text = build_sources(wds_source, xxhash_source)

        executable = work / "File Storage.exe"
        build_env = {**os.environ, "GOOS": "windows", "GOARCH": "amd64", "CGO_ENABLED": "0"}
        subprocess.run(
            [go, "build", "-trimpath", "-buildvcs=false", f"-ldflags=-s -w -H=windowsgui -X main.releaseVersion={VERSION}",
             "-o", str(executable), "."],
            cwd=PROJECT, env=build_env, check=True,
        )
        embed_executable_icon(executable, PROJECT / "web" / "file-storage.ico")
        go_root = subprocess.check_output([go, "env", "GOROOT"], cwd=PROJECT, text=True).strip()

        output = work / BUNDLE
        with ZipFile(output, "w") as bundle:
            add(bundle, executable.name, executable.read_bytes())
            add(bundle, "LEEME.txt", TO_USE.replace("\n", "\r\n").encode("utf-8-sig"))
            add(bundle, "motor/WinDirStat.exe", engine)
            add(bundle, "licencias/File Storage MIT.txt", (PROJECT / "LICENSE").read_bytes())
            add(bundle, "licencias/Go LICENSE.txt", (Path(go_root) / "LICENSE").read_bytes())
            add(bundle, "licencias/Go PATENTS.txt", (Path(go_root) / "PATENTS").read_bytes())
            add(bundle, "licencias/WinDirStat GPL-3.0.txt", license_text)
            add(bundle, "licencias/Fuentes de WinDirStat.zip", sources)
            add(bundle, "licencias/Origen de WinDirStat.txt", NOTICES.format(
                release=RELEASE, motor=MOTOR, sha=ENGINE_SHA256, source=WDS_SOURCE, xxhash=XXHASH_SOURCE
            ).encode("utf-8"))

        checksum = work / "Sumas SHA256.txt"
        checksum.write_text(f"{sha256(output.read_bytes())}  {BUNDLE}\n", encoding="utf-8")
        destination.mkdir(parents=True, exist_ok=True)
        for file in (output, checksum):
            file.replace(destination / file.name)
        print(destination / BUNDLE)


if __name__ == "__main__":
    arguments = argparse.ArgumentParser(description=__doc__)
    arguments.add_argument("--go", default="go", help="Ruta del compilador Go")
    arguments.add_argument("--dependencias", type=Path, help="Carpeta con los archivos oficiales descargados")
    options = arguments.parse_args()
    package(options.go, options.dependencias)
