<p align="center">
  <img src="https://raw.githubusercontent.com/MarcoFragola/file-storage/2d4601fec6a23c2a52f9ed097be5fb84d0ab9795/web/icono-descarga.png" alt="Icono de File Storage con una unidad, una lupa y la K de Kyndora" width="120" height="120">
</p>

<h1 align="center">File Storage</h1>
<p align="center"><strong>Analiza el espacio de tu sistema.</strong></p>
<p align="center">Windows x64 · Análisis local</p>
<p align="center"><a href="https://github.com/MarcoFragola/file-storage/releases/latest"><strong>Descargar File Storage para Windows</strong></a></p>

## Descargar y abrir

1. En **Assets**, descarga `File.Storage.para.Windows.x64.zip` y usa **Extraer todo**.
2. Abre `File Storage.exe` con doble clic. Deja la carpeta `motor` junto al ejecutable.
3. Elige una unidad o **Otra carpeta** y pulsa **Diagnosticar**.

Para usarlo desde el escritorio, pulsa **Crear acceso directo** en la barra superior.

> [!TIP]
> Pulsa **Cerrar** (**Quit** en inglés) para salir al instante. Si cierras la última pestaña, File Storage termina tras tres segundos.

## Qué puedes hacer

- **Carpetas** ordena los elementos por tamaño y **Mapa** representa cómo se reparte el espacio.
- **Comparar → Diagnóstico anterior** muestra el **+** en verde donde aumentó la ocupación y el **−** en rojo donde se liberó espacio. Sigue el cambio hasta el archivo. Los periodos de **30 días**, **3 meses** y **6 meses** se habilitan cuando hay un diagnóstico guardado de esa antigüedad.
- **Buscar** filtra nombres y extensiones. Puedes encontrar las carpetas conocidas de Windows en español o en inglés.
- **Duplicados** verifica el contenido de los archivos candidatos. En unidades con muchos archivos puede rondar los diez minutos. Puedes seguir usando el ordenador con la pestaña abierta y pulsar **Cancelar** si quieres detener la búsqueda.

El análisis se ejecuta en tu equipo y solo lee los archivos que examina. Los diagnósticos se guardan localmente para poder compararlos.

## Pruebas y avisos de Windows

Se comprobó el arranque en dos ordenadores con Windows. Microsoft Security Intelligence emitió el dictamen **Not malware** para el ejecutable publicado y confirmó que corrigió el bloqueo de Smart App Control.

Si Windows impide abrir File Storage, mantén la protección activa y revisa **Seguridad de Windows → Historial de protección**. Un evento **3077** para `File Storage.exe` en el registro **CodeIntegrity → Operativo** del Visor de eventos indica un bloqueo por directiva. [Guía de Microsoft](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/operations/event-id-explanations)

Compara la huella SHA-256 del ZIP con `Sumas.SHA256.txt` de la release para verificar la descarga.

```powershell
Get-FileHash -LiteralPath 'File.Storage.para.Windows.x64.zip' -Algorithm SHA256
```

El ZIP incluye los avisos de licencia de File Storage y la licencia y las fuentes de WinDirStat, su motor de análisis.
