<p align="center">
  <img src="web/icono-descarga.png" alt="Icono de File Storage con una unidad, una lupa y la K de Kyndora" width="120" height="120">
</p>

<h1 align="center">File Storage</h1>

<p align="center"><strong>Analiza el espacio de tu sistema.</strong></p>
<p align="center">Windows x64 · Análisis local</p>

File Storage analiza unidades y carpetas con el motor oficial de WinDirStat. Compara dos diagnósticos y sigue el **+** en verde o el **−** en rojo por las carpetas hasta encontrar el archivo que explica el cambio de espacio.

## Descargar y abrir

El ZIP portátil de la **1.0.0** y su suma SHA-256 están en la [release oficial de GitHub](https://github.com/MarcoFragola/file-storage/releases/tag/v1.0.0).

1. En **Assets**, descarga `File.Storage.para.Windows.x64.zip` y extrae todo el ZIP en una carpeta.
2. Abre **File Storage.exe** con doble clic. Deja la carpeta `motor` junto al ejecutable.
3. Pulsa **Diagnosticar**. La unidad de Windows viene seleccionada. **Otra carpeta** abre un cuadro sobre File Storage. Puedes elegir una de las ubicaciones de Windows, recorrer sus carpetas o pegar una ruta local.
4. Antes de cerrar la pestaña, pulsa **Cerrar** (**Quit** en inglés) para salir al instante. Si cierras la última pestaña, File Storage da tres segundos de margen para una recarga. Después cancela el análisis activo y termina el ejecutable.

Para usarlo desde el escritorio, pulsa **Crear acceso directo** en la barra superior. File Storage copia el programa para tu cuenta a `%LOCALAPPDATA%\Programs\File Storage`. El ejecutable, la interfaz y el acceso directo usan el icono con la lupa y la K de Kyndora. La versión abierta aparece al pie de la página.

Los cambios del código se incorporan al ejecutable al volver a compilar. Para actualizar, extrae el ZIP de la nueva versión y ábrela desde esa carpeta. Si usas un acceso directo, pulsa **Crear acceso directo** desde la nueva versión para actualizarlo. El historial local se conserva.

## Qué puedes ver

- **Carpetas** ordena los elementos de cada nivel por tamaño. Pulsa el nombre para entrar en una carpeta. La ruta o la flecha **↗** abren el Explorador. Para los archivos, abren la carpeta que los contiene.
- **Mapa** representa cada elemento mediante un rectángulo proporcional a su tamaño. Pulsa una carpeta del mapa para bajar de nivel. La columna lateral resume el espacio por tipo de archivo.
- **Buscar** filtra nombres y extensiones. Puedes elegir archivos o carpetas y establecer un tamaño mínimo. Las carpetas conocidas de Windows se muestran en el idioma de la interfaz y se pueden buscar en español o en inglés. Por ejemplo, **Descargas** encuentra la carpeta que Windows tiene configurada aunque su ruta contenga `Downloads`.
- **Duplicados** busca grupos con el mismo tamaño y hash de contenido. Se ejecuta al pulsar su botón. Cada grupo muestra las rutas para revisarlas en el Explorador.

La búsqueda de duplicados puede tardar varios minutos y rondar los diez en unidades con muchos archivos. El tiempo depende de la cantidad y el tamaño de los candidatos, porque File Storage comprueba su contenido. Puedes seguir usando el ordenador mientras trabaja en segundo plano. Deja abierta la pestaña de File Storage hasta que termine.

**En disco** muestra la asignación física que informa WinDirStat para los elementos leídos. **Lógico** muestra la longitud de los archivos. El espacio ocupado de la unidad viene de Windows. Los enlaces físicos, los archivos comprimidos, los permisos y las reservas del sistema explican por qué pueden diferir. El tamaño de una carpeta incluye sus subcarpetas. `1 GiB` equivale a `1.024 MiB`.

### Seguir los cambios de espacio

1. Pulsa **Comparar → Diagnóstico anterior** al terminar un diagnóstico. Si esa ubicación se analiza por primera vez, File Storage guarda la base para la siguiente vez.
2. Pulsa **Aumentos** o **Reducciones** y entra en las carpetas para seguir cada cambio hasta el archivo. El **Balance de ocupación** muestra el cambio neto de la carpeta que estás viendo. Las ramas con cambios internos aparecen aunque el balance sea cero.
3. Las filas nuevas llevan **+** en verde y las eliminadas llevan **−** en rojo. Las rutas que siguen existiendo o cuya ausencia no se puede comprobar se marcan como **No detectado**.
4. Los periodos de **30 días**, **3 meses** y **6 meses** se habilitan cuando hay una medición de esa antigüedad para la misma ubicación. La comparación emplea la más cercana al inicio del periodo entre las mediciones de esa fecha o anteriores. El cuadro muestra la fecha usada.

El historial guardado se puede seguir usando al actualizar. Los cambios se calculan por ruta. Por ejemplo, mover un archivo a la Papelera reduce el tamaño de su carpeta anterior y aumenta el de la Papelera.

### Durante la espera

La barra en movimiento indica actividad y el reloj muestra el tiempo transcurrido. En el panel de espera puedes alternar entre el rebote **STORAGE**, con chispas en las esquinas, y **Atari**, con marcador, pausa y controles por teclado, ratón o toque. **Cancelar** detiene el diagnóstico o la búsqueda de duplicados.

## Seguridad y privacidad

- El diagnóstico normal consulta nombres, rutas y tamaños. La búsqueda opcional de duplicados lee el contenido de los archivos candidatos. Las decisiones sobre tus archivos se hacen desde el Explorador.
- El motor usa los permisos de tu cuenta. File Storage admite unidades locales y excluye enlaces simbólicos, uniones y puntos de montaje del recorrido. La búsqueda de duplicados omite enlaces de archivos en la nube reconocidos por WinDirStat.
- La interfaz se sirve en `127.0.0.1` y funciona sin conexión. El informe del motor y su configuración temporal se retiran al terminar o cancelar. El historial conserva rutas y tamaños comprimidos en `%LOCALAPPDATA%\File Storage\Historial`. Guarda los dos diagnósticos más recientes por ubicación y conserva referencias diarias, semanales y mensuales durante un año. Cada diagnóstico de una unidad grande puede ocupar decenas de megabytes de historial.
- El motor de WinDirStat conserva su firma original. El lanzador **File Storage.exe** de la 1.0.0 se compiló sin firma de editor.

Para verificar la descarga de GitHub, compara el resultado con el SHA-256 de `Sumas.SHA256.txt`.

```powershell
Get-FileHash -LiteralPath 'File.Storage.para.Windows.x64.zip' -Algorithm SHA256
```

### Si Windows impide abrir File Storage

Mantén la protección activa mientras identificas la causa. **Desbloquear**, en las propiedades del archivo, quita la marca de procedencia de Internet. El Control inteligente de aplicaciones también evalúa ejecutables locales mediante su firma o reputación. [Reputación de aplicaciones en Windows](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)

Después del intento de apertura, busca una entrada de esa hora para `File Storage.exe` en **Seguridad de Windows → Historial de protección**. En **Visor de eventos → Registros de aplicaciones y servicios → Microsoft → Windows → CodeIntegrity → Operativo**, un evento **3077** que identifique el EXE confirma que una directiva de Control de aplicaciones lo bloqueó. Si el equipo está administrado por una organización, comparte con TI el nombre del archivo y el de la directiva. [Registros de Control de aplicaciones](https://learn.microsoft.com/en-us/windows/security/application-security/application-control/app-control-for-business/operations/event-id-explanations)

## Código y licencias

File Storage usa Go, HTML, CSS y JavaScript. Con Go 1.24 o posterior puedes ejecutar `go test ./...`. Para iniciar una compilación de desarrollo, descarga el [WinDirStat 2.9.3 portátil oficial](https://github.com/windirstat/windirstat/releases/tag/release/v2.9.3), extrae su carpeta `x64` y ejecuta `go run . -motor 'C:\ruta\x64\WinDirStat.exe'`. La prueba con el motor oficial lee la ruta de `FILESTORAGE_TEST_ENGINE`.

Para generar el ZIP y su suma SHA-256 en `Entrega`, ejecuta `python empaquetar.py` en Windows con Python 3.9 o posterior y Go en el PATH. Si usas el iniciador de Python para Windows, también puedes ejecutar `py empaquetar.py`. El empaquetador verifica las dependencias fijadas e incrusta el icono en el ejecutable. Para usar los archivos oficiales ya descargados, añade `--dependencias` y la ruta de su carpeta.

El código de File Storage usa la [licencia MIT](LICENSE). WinDirStat 2.9.3 se ejecuta como programa independiente bajo GPL-3.0 o posterior. El paquete lleva el ejecutable oficial, su aviso de licencia y las fuentes de esa versión en la carpeta `licencias`. La marca y el logotipo de Kyndora conservan los derechos de su titular. [Código de WinDirStat 2.9.3](https://github.com/windirstat/windirstat/tree/release/v2.9.3) · [Documentación de su interfaz de informes](https://github.com/windirstat/windirstat/wiki/Command-Line-and-CSV).

## Estado de 1.0.0

Se comprobaron el ZIP y su suma SHA-256, el icono del ejecutable y la firma de WinDirStat. El servidor de prueba se verificó en Chrome con informes generados por WinDirStat. Las pruebas cubrieron el selector de carpeta, el mapa, la búsqueda, los duplicados, la comparación de diagnósticos, la pantalla de espera y el cierre. La comparación también se comprobó con dos diagnósticos de unidad de gran tamaño.

El ejecutable del ZIP arrancó en Windows 11 con el Control inteligente de aplicaciones activo y con la marca de procedencia de Internet. Se comprobó que la interfaz local respondía, que WinDirStat completaba el diagnóstico de una carpeta de prueba y que el proceso terminaba al solicitar el cierre.

En un segundo ordenador con Windows se verificó la apertura de la 1.0.0 tras extraer el ZIP y ejecutar `File Storage.exe`.

El 8 de diciembre de 2026, Microsoft Security Intelligence concluyó el análisis de `File Storage.exe` con el dictamen **Not malware**. Microsoft confirmó que el bloqueo de Smart App Control era incorrecto y que lo corrigió para el ejecutable enviado.
