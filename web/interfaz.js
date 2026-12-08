"use strict";

const words = {
  es: {
    heading: "Diagnóstico de espacio", intro: "Encuentra qué ocupa espacio en tu unidad.",
    target: "Ubicación a analizar", privacy: "Local · Solo lectura", system: "Unidad del sistema",
    drive: "Unidad", choose: "Otra carpeta", scan: "Diagnosticar", cancel: "Cancelar",
    wait: "Una unidad con muchos archivos puede tardar varios minutos.",
    running: "Diagnosticando", reading: "Preparando resultados", saving: "Guardando historial", runningDuplicates: "Buscando duplicados",
    inProgress: "Análisis en curso", waitingModes: "Pantalla de espera", bounce: "Rebote", game: "Atari",
    pauseGame: "Pausar juego", resumeGame: "Reanudar juego", restartGame: "Reiniciar",
    score: "Puntos", level: "Nivel", gameControls: "Mueve la pala con las flechas, el ratón o el dedo.",
    pause: "Pausar animación", resume: "Reanudar animación", cancelled: "Diagnóstico cancelado.",
    cancelledDuplicates: "Búsqueda de duplicados cancelada.", ready: "Diagnóstico completado.",
    theme: "Cambiar tema", exit: "Cerrar File Storage", exitButton: "Cerrar",
    quitReminder: "Antes de cerrar la pestaña, pulsa Cerrar para salir al instante.", closed: "File Storage se cerró. Puedes cerrar esta pestaña.",
    disk: "Espacio de la unidad", catalogued: "Contenido analizado", size: "Tamaño",
    allocated: "En disco", logical: "Lógico", used: "ocupados", free: "disponibles",
    tree: "Carpetas", map: "Mapa", search: "Buscar", duplicates: "Duplicados", files: "Archivos",
    folder: "carpeta", folders: "carpetas", file: "archivo", fileCount: "archivos",
    all: "Todo", item: "Elemento", name: "Nombre o extensión", kind: "Tipo",
    history: "Comparar", currentScan: "Actual", previousScan: "Diagnóstico anterior",
    last30: "Últimos 30 días", last3Months: "Últimos 3 meses", last6Months: "Últimos 6 meses",
    order: "Orden", largest: "Mayor tamaño", smallest: "Menor tamaño", largestChange: "Mayor cambio",
    onlyChanges: "Solo cambios", baseline: "Base guardada", totalChange: "Balance de ocupación",
    increased: "Aumentos", reduced: "Reducciones", showIncreased: "Ver dónde aumentó el tamaño",
    showReduced: "Ver dónde se redujo el tamaño", noIncreases: "No hay aumentos en esta rama.",
    noReductions: "No hay reducciones en esta rama.",
    newItem: "Nuevo", removedItem: "Eliminado", unseenItem: "No detectado", changedInside: "Cambios dentro",
    noChanges: "No se registraron cambios en esta rama.",
    historyFirst: "Primera medición guardada. Vuelve a diagnosticar para ver los cambios.",
    historyError: "No se pudo guardar este diagnóstico en el historial.",
    comparing: "Comparando diagnósticos…", compareError: "No se pudo leer el diagnóstico guardado.",
    placeholder: "Ej. vídeo o .zip", minimum: "Mínimo (MiB)", mapTitle: "Distribución por tamaño",
    types: "Tipos en el diagnóstico", noExtension: "Sin extensión", other: "Resto",
    emptyMap: "Esta carpeta no tiene elementos con tamaño en esta vista.",
    findDuplicates: "Buscar archivos duplicados",
    duplicateDetail: "WinDirStat lee el contenido de archivos del mismo tamaño para comprobar si coinciden. El análisis se queda en este equipo.",
    fullMatch: "Hash de contenido completo", sampled: "Coincidencia parcial por muestreo",
    copies: "copias", duplicateGroups: "grupos", moreCopies: "Ver más rutas",
    noDuplicates: "No se encontraron archivos duplicados en la ubicación analizada.",
    noResults: "No hay elementos para mostrar.", loading: "Cargando resultados…",
    rows: "elementos", page: "Página", of: "de", previous: "Página anterior", next: "Página siguiente",
    openFolder: "Abrir carpeta en el Explorador", open: "Abrir en el Explorador",
    browse: "Explorar carpeta", opened: "Carpeta abierta en el Explorador.",
    openError: "Esa carpeta no está disponible en el Explorador.",
    genericError: "No se pudo completar la operación.",
    chooseFolder: "Elige una carpeta", folderPath: "Ruta de la carpeta", goTo: "Ir",
    parentFolder: "Carpeta superior", useFolder: "Usar esta carpeta", noFolders: "No hay subcarpetas.",
    shortcut: "Crear acceso directo", shortcutReady: "File Storage está disponible en el escritorio.",
    shortcutError: "No se pudo crear el acceso directo. Abre File Storage desde el ZIP extraído.",
    blocked: "Windows bloqueó el motor de WinDirStat.", integrity: "El motor de WinDirStat no coincide con la versión verificada.",
    missing: "Falta el motor. Extrae el ZIP completo y conserva la carpeta motor junto al ejecutable.",
    report: "WinDirStat no pudo completar el informe de esta ubicación.",
    invalidTarget: "Elige una carpeta accesible en una unidad local.",
    disconnected: "Se perdió la conexión con File Storage.", footer: "Análisis local con WinDirStat · Windows",
    coverage: "Resultados limitados a los elementos accesibles."
  },
  en: {
    heading: "Disk usage", intro: "Find what is taking up space on your drive.",
    target: "Location to scan", privacy: "Local · Read-only", system: "System drive",
    drive: "Drive", choose: "Another folder", scan: "Scan", cancel: "Cancel",
    wait: "A drive with many files may take several minutes.",
    running: "Scanning", reading: "Preparing results", saving: "Saving history", runningDuplicates: "Finding duplicates",
    inProgress: "Scan in progress", waitingModes: "Waiting screen", bounce: "Bounce", game: "Atari",
    pauseGame: "Pause game", resumeGame: "Resume game", restartGame: "Restart",
    score: "Score", level: "Level", gameControls: "Move the paddle with the arrow keys, mouse or touch.",
    pause: "Pause animation", resume: "Resume animation", cancelled: "Scan cancelled.",
    cancelledDuplicates: "Duplicate search cancelled.", ready: "Scan complete.",
    theme: "Switch theme", exit: "Quit File Storage", exitButton: "Quit",
    quitReminder: "Before closing the tab, select Quit to stop File Storage immediately.", closed: "File Storage has quit. You can close this tab.",
    disk: "Drive space", catalogued: "Scanned content", size: "Size",
    allocated: "On disk", logical: "File size", used: "used", free: "available",
    tree: "Folders", map: "Map", search: "Search", duplicates: "Duplicates", files: "Files",
    folder: "folder", folders: "folders", file: "file", fileCount: "files",
    all: "All", item: "Item", name: "Name or extension", kind: "Type",
    history: "Compare", currentScan: "Current", previousScan: "Previous scan",
    last30: "Last 30 days", last3Months: "Last 3 months", last6Months: "Last 6 months",
    order: "Sort", largest: "Largest first", smallest: "Smallest first", largestChange: "Biggest change",
    onlyChanges: "Changes only", baseline: "Saved baseline", totalChange: "Net space used",
    increased: "Increases", reduced: "Reductions", showIncreased: "Show where size increased",
    showReduced: "Show where size decreased", noIncreases: "There are no increases in this branch.",
    noReductions: "There are no reductions in this branch.",
    newItem: "New", removedItem: "Removed", unseenItem: "Not detected", changedInside: "Changes inside",
    noChanges: "No changes were recorded in this branch.",
    historyFirst: "First scan saved. Scan again to see what changed.",
    historyError: "This scan could not be saved to history.",
    comparing: "Comparing scans…", compareError: "The saved scan could not be read.",
    placeholder: "E.g. video or .zip", minimum: "Minimum (MiB)", mapTitle: "Size breakdown",
    types: "File types in this scan", noExtension: "No extension", other: "Other",
    emptyMap: "This folder has no items with a size in this view.",
    findDuplicates: "Find duplicate files",
    duplicateDetail: "WinDirStat reads the contents of files of the same size to check for matches. The scan stays on this computer.",
    fullMatch: "Full-content hash", sampled: "Sampled match",
    copies: "copies", duplicateGroups: "groups", moreCopies: "Show more paths",
    noDuplicates: "No duplicate files were found in the scanned location.",
    noResults: "There are no items to show.", loading: "Loading results…",
    rows: "items", page: "Page", of: "of", previous: "Previous page", next: "Next page",
    openFolder: "Open folder in Explorer", open: "Open in Explorer",
    browse: "Browse folder", opened: "Folder opened in Explorer.",
    openError: "That folder is unavailable in Explorer.",
    genericError: "The operation could not be completed.",
    chooseFolder: "Choose a folder", folderPath: "Folder path", goTo: "Go",
    parentFolder: "Parent folder", useFolder: "Use this folder", noFolders: "There are no subfolders.",
    shortcut: "Create desktop shortcut", shortcutReady: "File Storage is available on your desktop.",
    shortcutError: "Could not create the shortcut. Open File Storage from the extracted ZIP.",
    blocked: "Windows blocked the WinDirStat engine.", integrity: "The WinDirStat engine does not match the verified version.",
    missing: "The engine is missing. Extract the entire ZIP and keep the motor folder beside the executable.",
    report: "WinDirStat could not finish the report for this location.",
    invalidTarget: "Choose an accessible folder on a local drive.",
    disconnected: "The connection to File Storage was lost.", footer: "Local analysis with WinDirStat · Windows",
    coverage: "Results cover accessible items."
  }
};

const $ = (id) => document.getElementById(id);
const preferences = {
  read(key) { try { return sessionStorage.getItem(key); } catch { return null; } },
  write(key, value) { try { sessionStorage.setItem(key, value); } catch { /* Optional preference. */ } }
};
const motionPreference = matchMedia("(prefers-reduced-motion: reduce)");
const preferredLanguage = navigator.languages.map((value) => value.split("-")[0]).find((value) => value === "es" || value === "en");
let language = preferences.read("language") ?? preferredLanguage ?? "en";
if (language !== "es" && language !== "en") language = "es";
let theme = preferences.read("theme") ?? (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
let config = { volume: "", drives: [], folders: [] };
let chosenPath = "";
let status = { phase: "idle", revision: 0 };
let view = "tree";
let parent = 0;
let page = 1;
let pages = 1;
let resultKey = "";
let statusTimer = 0;
let filterTimer = 0;
let toastTimer = 0;
let requesting = false;
let picking = false;
let pickerRequest = null;
let pickerFolder = null;
let closed = false;
let browserSession = null;
let paused = false;
let waitingMode = "bounce";
let game = null;
let gameImport = null;
let gamePaused = false;
let gameScore = 0;
let gameLevel = 1;
let order = "descending";
let reference = "";
let changeDirection = "";
let pendingView = null;
let layout = null;
let currentTiles = [];

const t = (key) => words[language][key];
const number = (value) => new Intl.NumberFormat(language).format(value);
const isWorking = () => ["running", "reading", "saving"].includes(status.phase);
const metric = () => $("size").value;
const displayName = (row) => row.alias?.[language] ?? row.name;
const element = (tag, className = "", content) => {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (content !== undefined) node.textContent = content;
  return node;
};

function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  const use = document.createElementNS(svg.namespaceURI, "use");
  svg.setAttribute("class", "icon");
  svg.setAttribute("aria-hidden", "true");
  use.setAttribute("href", "#i-" + name);
  svg.append(use);
  return svg;
}

function bytes(value) {
  if (value === 0) return "0 B";
  const suffix = ["B", "KiB", "MiB", "GiB", "TiB", "PiB"];
  const power = Math.max(0, Math.min(suffix.length - 1, Math.floor(Math.log(value) / Math.log(1024))));
  const formatted = new Intl.NumberFormat(language, { maximumFractionDigits: power ? 1 : 0 });
  return formatted.format(value / (1024 ** power)) + " " + suffix[power];
}

function amount(count, singular, plural) {
  return number(count) + " " + t(count === 1 ? singular : plural);
}

function setLabel(node, text) {
  node.setAttribute("aria-label", text);
  node.title = text;
}

async function request(endpoint, body, signal) {
  const options = body === undefined ? { signal } : {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
    signal
  };
  const response = await fetch("/api/" + endpoint, options);
  if (!response.ok) throw new Error(String(response.status));
  return response.status === 204 ? undefined : response.json();
}

function translate() {
  document.documentElement.lang = language;
  document.documentElement.dataset.theme = theme;
  for (const node of document.querySelectorAll("[data-i18n]")) node.textContent = t(node.dataset.i18n);
  for (const node of document.querySelectorAll("[data-title]")) setLabel(node, t(node.dataset.title));
  for (const node of document.querySelectorAll("[data-aria]")) node.setAttribute("aria-label", t(node.dataset.aria));
  for (const node of document.querySelectorAll("[data-placeholder]")) node.placeholder = t(node.dataset.placeholder);
  for (const button of document.querySelectorAll("[data-lang]")) button.setAttribute("aria-pressed", String(button.dataset.lang === language));
  $("theme").replaceChildren(icon(theme === "dark" ? "sun" : "moon"));
}

function renderTargets() {
  const select = $("target");
  const selected = select.value;
  select.replaceChildren();
  for (const drive of config.drives) {
    const option = element("option", "", (drive === config.volume ? t("system") : t("drive")) + " · " + drive);
    option.value = drive;
    select.append(option);
  }
  if (chosenPath && !config.drives.includes(chosenPath)) {
    const alias = config.folders.find((folder) => folder.path.toLowerCase() === chosenPath.toLowerCase());
    const option = element("option", "", alias ? alias[language] : chosenPath);
    option.title = chosenPath;
    option.value = chosenPath;
    select.append(option);
  }
  const options = Array.from(select.options, (option) => option.value);
  select.value = options.includes(selected) ? selected : options.includes(config.volume) ? config.volume : options[0] ?? "";
}

function toast(key) {
  clearTimeout(toastTimer);
  $("toast").textContent = t(key);
  $("toast").hidden = false;
  toastTimer = setTimeout(() => { $("toast").hidden = true; }, 4800);
}

function feedback(key, error = false) {
  const node = $("feedback");
  const message = key ? t(key) : "";
  node.hidden = !key;
  if (node.textContent !== message) node.textContent = message;
  node.dataset.error = String(error);
}

function setFeedback() {
  if (closed) return feedback("closed");
  if (status.phase === "error") {
    const key = status.error === "target" ? "invalidTarget" : status.error;
    return feedback(t(key) ? key : "genericError", true);
  }
  if (status.phase === "cancelled") {
    return feedback(status.job === "duplicates" ? "cancelledDuplicates" : "cancelled");
  }
  feedback(status.phase === "ready" && status.job === "scan" ? "ready" : "");
}

function paintAnimation(show) {
  const stage = $("animation");
  if (stage.hidden === !show) return;
  stage.hidden = !show;
  if (!show) {
    $("screen").replaceChildren();
    paused = false;
    waitingMode = "bounce";
    gamePaused = false;
    game?.setActive(false);
    game?.reset();
    return;
  }
  updateWaitingMode();
}

function updateWaitingMode() {
  const playing = waitingMode === "game";
  $("screen").hidden = playing;
  $("game").hidden = !playing;
  for (const button of document.querySelectorAll("[data-mode]")) {
    button.setAttribute("aria-pressed", String(button.dataset.mode === waitingMode));
  }
  if (playing) {
    $("screen").replaceChildren();
  } else if (!$("screen").firstElementChild) {
    const iframe = element("iframe");
    iframe.src = "/rebote.html";
    iframe.title = "STORAGE";
    iframe.tabIndex = -1;
    iframe.setAttribute("aria-hidden", "true");
    iframe.setAttribute("sandbox", "allow-scripts");
    iframe.addEventListener("load", updateMotionControl);
    $("screen").replaceChildren(iframe);
  }
  updateMotionControl();
}

function updateMotionControl() {
  const playing = waitingMode === "game";
  $("motion").hidden = !playing && motionPreference.matches;
  $("motion").textContent = t(playing ? (gamePaused ? "resumeGame" : "pauseGame") : (paused ? "resume" : "pause"));
  game?.setActive(playing && !$("animation").hidden && !gamePaused && !document.hidden);
  if (!playing) $("screen").querySelector("iframe")?.contentWindow.postMessage({ type: "storage-motion", paused }, "*");
}

function displayGameScore() {
  $("score").textContent = t("score") + " · " + number(gameScore);
  $("level").textContent = t("level") + " " + number(gameLevel);
}

async function chooseWaitingMode(mode) {
  if ($("animation").hidden || mode === waitingMode) return;
  waitingMode = mode;
  updateWaitingMode();
  if (mode !== "game") return;
  try {
    gameImport ??= import("/juego.js");
    const { createBrickGame } = await gameImport;
    if (!game) game = createBrickGame($("bricks"), (score, level) => {
      gameScore = score;
      gameLevel = level;
      displayGameScore();
    });
    updateMotionControl();
    if (waitingMode === "game" && !$("animation").hidden) $("bricks").focus({ preventScroll: true });
  } catch {
    waitingMode = "bounce";
    gameImport = null;
    updateWaitingMode();
    toast("genericError");
  }
}

function paintStatus() {
  const working = isWorking();
  const locked = working || requesting || picking || closed;
  $("target").disabled = locked || !$("target").options.length;
  $("choose").disabled = locked;
  $("scan").disabled = locked || !$("target").value;
  $("find-duplicates").disabled = locked || !status.result;
  $("exit").disabled = closed;
  $("quit-reminder").hidden = closed;
  $("scan-details").hidden = !working;
  if (working) {
    const elapsed = Math.max(0, Date.now() - status.started);
    const seconds = Math.floor(elapsed / 1000);
    const key = status.phase === "reading" || status.phase === "saving" ? status.phase : status.job === "duplicates" ? "runningDuplicates" : "running";
    if ($("scan-title").textContent !== t(key)) $("scan-title").textContent = t(key);
    $("elapsed").textContent = "· " + Math.floor(seconds / 60) + ":" + String(seconds % 60).padStart(2, "0");
    paintAnimation(elapsed >= 1300);
  } else {
    paintAnimation(false);
  }
  setFeedback();
}

function paintSummary() {
  const result = status.result;
  $("analysis").hidden = !result;
  $("disclosure").hidden = !result;
  if (!result) return;
  $("root-size").textContent = bytes(result[metric()]);
  const alternate = metric() === "allocated" ? "logical" : "allocated";
  $("alternate-size").textContent = t(alternate) + " · " + bytes(result[alternate]);
  $("counts").textContent = amount(result.folders, "folder", "folders") + " · " + amount(result.files, "file", "fileCount");
  $("volume").hidden = !result.volume;
  if (result.volume) {
    const disk = result.volume;
    $("disk-capacity").textContent = bytes(disk.capacity);
    $("disk-used").textContent = bytes(disk.used) + " " + t("used");
    $("disk-free").textContent = bytes(disk.available) + " " + t("free");
    $("disk-meter").style.width = (100 * disk.used / disk.capacity) + "%";
  }
}

function acceptState(next) {
  if (next.revision !== status.revision && next.job === "scan") {
    view = "tree";
    parent = 0;
    page = 1;
    changeDirection = "";
    pendingView?.abort();
  }
  status = next;
  if (status.result && reference && !status.result.references?.[reference]) {
    reference = "";
    if (order === "change") order = "descending";
  }
  paintStatus();
  paintSummary();
  const key = next.result ? next.revision + ":" + next.duplicate : "";
  if (key !== resultKey) {
    resultKey = key;
    if (key) void loadView();
  }
}

async function poll() {
  clearTimeout(statusTimer);
  if (closed) return;
  try {
    acceptState(await request("estado"));
    if (isWorking()) statusTimer = setTimeout(poll, 350);
  } catch {
    feedback("disconnected", true);
    statusTimer = setTimeout(poll, 1200);
  }
}

async function start(duplicates = false) {
  if (requesting || isWorking() || closed) return;
  requesting = true;
  paintStatus();
  let failed = false;
  try {
    const endpoint = duplicates ? "duplicados" : "iniciar";
    const body = duplicates ? { revision: status.revision } : { path: $("target").value };
    acceptState(await request(endpoint, body));
    if (duplicates) window.scrollTo({ top: 0, behavior: "instant" });
    if (isWorking()) statusTimer = setTimeout(poll, 320);
  } catch { failed = true; }
  finally {
    requesting = false;
    paintStatus();
    if (failed) feedback("genericError", true);
  }
}

function pickerMessage(key = "") {
  $("picker-message").textContent = key ? t(key) : "";
  $("picker-message").hidden = !key;
}

function renderPickerPlaces() {
  const places = $("picker-places");
  places.replaceChildren();
  const shortcuts = [...config.drives.map((path) => ({ path, label: path })),
    ...config.folders.slice(0, 6).map((folder) => ({ path: folder.path, label: folder[language] }))];
  for (const place of shortcuts) {
    const button = element("button", "", place.label);
    button.type = "button";
    button.title = place.path;
    button.addEventListener("click", () => void visitFolder(place.path));
    places.append(button);
  }
}

async function visitFolder(path) {
  pickerRequest?.abort();
  const call = new AbortController();
  pickerRequest = call;
  pickerFolder = null;
  $("picker-path").value = path;
  $("picker-use").disabled = true;
  $("picker-parent").disabled = true;
  $("picker-list").replaceChildren();
  pickerMessage("loading");
  try {
    const result = await request("carpetas", { path }, call.signal);
    if (call.signal.aborted) return;
    pickerFolder = result;
    $("picker-path").value = result.path;
    $("picker-use").disabled = false;
    $("picker-parent").disabled = !result.parent;
    const content = document.createDocumentFragment();
    for (const folder of result.folders) {
      const button = element("button", "picker-item");
      button.type = "button";
      button.title = folder.path;
      button.append(icon("folder"), element("span", "", displayName(folder)));
      button.addEventListener("click", () => void visitFolder(folder.path));
      content.append(button);
    }
    $("picker-list").replaceChildren(content);
    pickerMessage(result.folders.length ? "" : "noFolders");
  } catch (error) {
    if (error.name !== "AbortError") pickerMessage("invalidTarget");
  }
}

function choose() {
  if (picking || isWorking() || closed) return;
  picking = true;
  paintStatus();
  renderPickerPlaces();
  $("folder-picker").showModal();
  $("picker-path").focus();
  void visitFolder($("target").value || config.volume);
}
function actionButton(symbol, title, action) {
  const button = element("button", "icon-button");
  button.type = "button";
  button.append(icon(symbol));
  setLabel(button, title);
  button.addEventListener("click", action);
  return button;
}

async function openFolder(row, duplicate = false) {
  try {
    const { inFront } = await request("abrir", { id: row.id, revision: status.revision, duplicate });
    if (!inFront) toast("opened");
  } catch { toast("openError"); }
}

async function setParent(id) {
  parent = id;
  page = 1;
  if (view === "search") view = "tree";
  await loadView();
  $("breadcrumbs").querySelector('[aria-current="location"]')?.focus({ preventScroll: true });
}

function updateTabs() {
  for (const button of document.querySelectorAll("[data-view]")) {
    button.setAttribute("aria-pressed", String(button.dataset.view === view));
  }
}

function updateViewControls() {
  updateTabs();
  const tree = view === "tree";
  const comparing = tree && Boolean(reference);
  $("branch-tools").hidden = !tree && view !== "search";
  $("history-control").hidden = !tree;
  $("changes-filter").hidden = !comparing;
  $("reference").value = reference;
  $("order").querySelector('[value="change"]').disabled = !comparing;
  $("order").value = comparing || order !== "change" ? order : "descending";
  const references = status.result?.references ?? {};
  for (const option of $("reference").options) {
    option.disabled = Boolean(option.value && !references[option.value]);
    option.title = references[option.value] ? formatDate(references[option.value]) : "";
  }
  const note = status.result?.historyError ? "historyError" : tree && !references.previous ? "historyFirst" : "";
  $("history-status").hidden = !note || view !== "tree";
  $("history-status").textContent = note ? t(note) : "";
  if (!comparing) $("compare-summary").hidden = true;
  $("filters").hidden = view !== "search";
  $("size-control").hidden = view === "duplicates";
  $("duplicate-intro").hidden = view !== "duplicates" || status.duplicate;
  $("location").hidden = view === "search" || view === "duplicates";
  $("map-panel").hidden = view !== "map";
  $("table-panel").hidden = view === "duplicates";
  $("duplicate-results").hidden = view !== "duplicates" || !status.duplicate;
}

function formatDate(timestamp) {
  return new Intl.DateTimeFormat(language, { dateStyle: "medium", timeStyle: "short" }).format(timestamp);
}

function deltaBadge(row) {
  if (!row.change) return null;
  const label = { new: "newItem", removed: "removedItem", unseen: "unseenItem", inside: "changedInside" }[row.change];
  const delta = row.delta ?? 0;
  const style = row.change === "unseen" ? "unseen" : row.change === "new" || delta > 0 ? "gain" : row.change === "removed" || delta < 0 ? "loss" : "";
  const badge = element("span", "delta-badge " + style);
  if (delta || row.change === "new" || row.change === "removed") {
    const sign = delta < 0 || row.change === "removed" ? "−" : "+";
    badge.append(element("span", "", sign + bytes(Math.abs(delta))));
  }
  if (label) badge.append(element("span", "", t(label)));
  return badge;
}

function renderComparison(result) {
  $("compare-summary").hidden = !result.baseline;
  if (!result.baseline) return;
  $("compare-date").textContent = t("baseline") + " · " + formatDate(result.baseline);
  const total = result.crumbs.at(-1).delta ?? 0;
  const summary = $("compare-total");
  summary.replaceChildren();
  for (const [direction, key, title, action, sign, color] of [
    ["increase", "increased", "increased", "showIncreased", "+", "gain"],
    ["decrease", "reduced", "reduced", "showReduced", "−", "loss"]
  ]) {
    const value = result.movement?.[key] ?? 0;
    const canFilter = value > 0 || direction === changeDirection;
    const control = element(canFilter ? "button" : "span", "compare-chip " + color);
    control.append(element("span", "", t(title)), element("strong", "", (value ? sign : "") + bytes(value)));
    if (canFilter) {
      control.type = "button";
      control.id = "comparison-" + direction;
      control.setAttribute("aria-label", t(action) + " · " + sign + bytes(value));
      control.setAttribute("aria-pressed", String(direction === changeDirection));
      control.addEventListener("click", async () => {
        changeDirection = direction === changeDirection ? "" : direction;
        $("changes-only").checked = true;
        page = 1;
        await loadView();
        $("comparison-" + direction)?.focus({ preventScroll: true });
      });
    }
    summary.append(control);
  }
  const balance = element("span", "compare-chip balance");
  const sign = total ? (total < 0 ? "−" : "+") : "";
  balance.append(element("span", "", t("totalChange")), element("strong", "", sign + bytes(Math.abs(total))));
  summary.append(balance);
}

function renderBreadcrumb(rows) {
  const bar = $("breadcrumbs");
  bar.replaceChildren();
  rows.forEach((row, index) => {
    if (index) bar.append(icon("right"));
    const button = element("button", "", displayName(row));
    button.type = "button";
    button.title = row.path;
    if (index === rows.length - 1) button.setAttribute("aria-current", "location");
    else button.addEventListener("click", () => void setParent(row.id));
    const crumb = element("span", "crumb-entry");
    crumb.append(button);
    const badge = deltaBadge(row);
    if (badge) crumb.append(badge);
    bar.append(crumb);
  });
  const current = rows.at(-1);
  $("open-current").hidden = !current || current.id < 0;
  $("open-current").onclick = current?.id >= 0 ? () => void openFolder(current) : null;
}

function renderTable(rows) {
  const table = $("rows");
  table.replaceChildren();
  for (const row of rows) {
    const tr = element("tr");
    const title = element("td");
    const item = element("div", "item");
    const symbol = element("span", row.folder ? "item-icon folder" : "item-icon");
    symbol.append(icon(row.folder ? "folder" : "file"));
    const text = element("div", "item-main");
    const titleText = displayName(row);
    const name = element(row.folder ? "button" : "span", "item-name", titleText);
    if (row.folder) {
      name.type = "button";
      name.addEventListener("click", () => void setParent(row.id));
      name.title = t("browse");
    }
    const path = element(row.id < 0 ? "span" : "button", "item-path", row.path);
    path.title = row.path;
    if (row.id >= 0) {
      path.type = "button";
      path.setAttribute("aria-label", t("open") + " · " + row.path);
      path.addEventListener("click", () => void openFolder(row));
    }
    text.append(name, path);
    item.append(symbol, text);
    title.append(item);
    const size = element("td", "size-column");
    size.append(element("div", "", row.id < 0 ? "—" : bytes(row[metric()])));
    const badge = deltaBadge(row);
    if (badge) size.append(badge);
    const actions = element("td");
    if (row.id >= 0) actions.append(actionButton("arrow", t("open") + " · " + titleText, () => void openFolder(row)));
    tr.append(title, size, actions);
    table.append(tr);
  }
  $("table-panel").hidden = rows.length === 0;
}

function renderTiles() {
  const bounds = $("treemap").getBoundingClientRect();
  if (!bounds.width || !bounds.height) return;
  if (layout && layout.width === bounds.width && layout.height === bounds.height) return;
  layout = bounds;
  const container = $("tiles");
  container.replaceChildren();
  if (!currentTiles.length) {
    container.append(element("p", "no-map", t("emptyMap")));
    return;
  }
  const sizeKey = metric();
  const total = currentTiles.reduce((sum, item) => sum + item[sizeKey], 0);
  function draw(rows, x, y, width, height, size) {
    if (rows.length === 1) {
      const row = rows[0];
      const other = row.id < 0;
      const title = other ? t("other") : displayName(row);
      const tile = element(other ? "div" : "button", other ? "tile other" : "tile");
      if (!other) {
        tile.type = "button";
        tile.addEventListener("click", () => row.folder ? void setParent(row.id) : void openFolder(row));
      }
      const label = title + " · " + bytes(row[sizeKey]);
      tile.title = label;
      if (!other) tile.setAttribute("aria-label", label);
      tile.style.left = (100 * x / bounds.width) + "%";
      tile.style.top = (100 * y / bounds.height) + "%";
      tile.style.width = (100 * width / bounds.width) + "%";
      tile.style.height = (100 * height / bounds.height) + "%";
      if (width > 58 && height > 34) tile.append(element("strong", "", title));
      else tile.classList.add("small");
      if (width > 58 && height > 48) tile.append(element("span", "", bytes(row[sizeKey])));
      container.append(tile);
      return;
    }
    let split = 1;
    let first = rows[0][sizeKey];
    while (split < rows.length - 1 && first + rows[split][sizeKey] / 2 < size / 2) {
      first += rows[split][sizeKey];
      split++;
    }
    const left = rows.slice(0, split);
    const right = rows.slice(split);
    if (width >= height) {
      const fraction = width * first / size;
      draw(left, x, y, fraction, height, first);
      draw(right, x + fraction, y, width - fraction, height, size - first);
    } else {
      const fraction = height * first / size;
      draw(left, x, y, width, fraction, first);
      draw(right, x, y + fraction, width, height - fraction, size - first);
    }
  }
  draw(currentTiles, 0, 0, bounds.width, bounds.height, total);
}

function renderMap(result) {
  currentTiles = result.tiles ?? [];
  layout = null;
  renderTiles();
  $("type-rows").replaceChildren();
  const totals = result.types ?? [];
  const sizeKey = metric();
  const total = status.result[sizeKey];
  for (const row of totals) {
    const type = element("div", "type-row");
    const text = element("span", "type-name", row.extension || t("noExtension"));
    text.title = text.textContent + " · " + amount(row.files, "file", "fileCount");
    const meter = element("div", "type-meter");
    meter.setAttribute("aria-hidden", "true");
    const bar = element("span");
    bar.style.width = (total ? 100 * Math.min(row[sizeKey], total) / total : 0) + "%";
    meter.append(bar);
    type.append(text, element("span", "", bytes(row[sizeKey])), meter);
    $("type-rows").append(type);
  }
}

function renderDuplicates(result) {
  const container = $("duplicate-results");
  container.replaceChildren();
  const revision = status.revision;
  for (const [index, group] of result.groups.entries()) {
    const details = element("details", "duplicate-group");
    details.open = index === 0;
    const label = number(group.copies) + " " + t("copies") + " · " + bytes(group.logical) + " · " + t(group.sampled ? "sampled" : "fullMatch");
    details.append(element("summary", "", label));
    const files = element("div");
    const appendFile = (row) => {
      const item = element("div", "duplicate-item");
      const text = element("div", "item-main");
      const path = element("span", "item-path", row.path);
      path.title = row.path;
      text.append(element("span", "item-name", row.name), path);
      item.append(text, actionButton("arrow", t("open") + " · " + row.name, () => void openFolder(row, true)));
      files.append(item);
    };
    group.files.forEach(appendFile);
    details.append(files);
    if (group.files.length < group.copies) {
      const more = element("button", "button duplicate-more", t("moreCopies"));
      more.type = "button";
      let copyPage = 2;
      more.addEventListener("click", async () => {
        more.disabled = true;
        try {
          const next = await request("resultados?" + new URLSearchParams({
            view: "copies", revision, group: group.id, page: copyPage
          }));
          next.files.forEach(appendFile);
          copyPage++;
          more.hidden = !next.more;
        } catch { toast("genericError"); }
        finally { more.disabled = false; }
      });
      details.append(more);
    }
    container.append(details);
  }
  container.hidden = result.groups.length === 0;
}

function resultsMessage(key = "") {
  $("results-message").textContent = key ? t(key) : "";
  $("results-message").hidden = !key;
}

function showPage(result) {
  page = result.page;
  pages = result.pages;
  const total = number(result.count) + " " + t(view === "duplicates" ? "duplicateGroups" : "rows");
  const count = t("page") + " " + number(page) + " " + t("of") + " " + number(pages);
  $("page-info").textContent = pages > 1 ? total + " · " + count : total;
  $("previous").hidden = $("next").hidden = pages <= 1;
  $("previous").disabled = page <= 1;
  $("next").disabled = page >= pages;
  $("pagination").hidden = !result.count;
}

async function loadView() {
  pendingView?.abort();
  if (!status.result) return;
  updateViewControls();
  $("pagination").hidden = true;
  if (view === "duplicates" && !status.duplicate) {
    resultsMessage();
    return;
  }
  const abort = new AbortController();
  pendingView = abort;
  const comparing = view === "tree" && Boolean(reference);
  const selection = comparing || order !== "change" ? order : "descending";
  const params = new URLSearchParams({ view, parent, page, revision: status.revision, size: metric(), order: selection });
  if (comparing) {
    params.set("compare", reference);
    if ($("changes-only").checked) params.set("changes", "1");
    if (changeDirection) params.set("direction", changeDirection);
  }
  if (view === "search") {
    params.set("q", $("query").value);
    params.set("min", $("minimum").value);
    params.set("kind", $("kind").value);
  }
  resultsMessage(comparing ? "comparing" : "loading");
  try {
    const api = await request("resultados?" + params, undefined, abort.signal);
    if (abort.signal.aborted) return;
    if (view === "duplicates") renderDuplicates(api);
    else {
      if (api.crumbs) renderBreadcrumb(api.crumbs);
      renderComparison(api);
      renderTable(api.rows);
      if (view === "map") renderMap(api);
    }
    const empty = view === "duplicates" ? "noDuplicates" : !comparing ? "noResults"
      : changeDirection === "increase" ? "noIncreases" : changeDirection === "decrease" ? "noReductions" : "noChanges";
    resultsMessage(api.count ? "" : empty);
    showPage(api);
  } catch (error) {
    if (error.name !== "AbortError") {
      $("table-panel").hidden = true;
      $("compare-summary").hidden = true;
      resultsMessage(comparing ? "compareError" : "genericError");
    }
  }
}

for (const button of document.querySelectorAll("[data-view]")) {
  button.addEventListener("click", () => {
    view = button.dataset.view;
    if (view !== "tree" && parent < 0) parent = 0;
    page = 1;
    void loadView();
    if (view === "search") $("query").focus();
  });
}

function delayedSearch() {
  clearTimeout(filterTimer);
  filterTimer = setTimeout(() => {
    if (view !== "search") return;
    page = 1;
    void loadView();
  }, 185);
}
$("query").addEventListener("input", delayedSearch);
$("minimum").addEventListener("input", delayedSearch);
$("kind").addEventListener("change", delayedSearch);
$("size").addEventListener("change", () => {
  page = 1;
  paintSummary();
  void loadView();
});
$("reference").addEventListener("change", () => {
  reference = $("reference").value;
  changeDirection = "";
  if (parent < 0) parent = 0;
  order = reference ? "change" : "descending";
  $("changes-only").checked = true;
  page = 1;
  void loadView();
});
$("order").addEventListener("change", () => {
  order = $("order").value;
  page = 1;
  void loadView();
});
$("changes-only").addEventListener("change", () => {
  if (!$("changes-only").checked) changeDirection = "";
  page = 1;
  void loadView();
});
$("previous").addEventListener("click", () => { if (page > 1) { page--; void loadView(); } });
$("next").addEventListener("click", () => { if (page < pages) { page++; void loadView(); } });
$("scan").addEventListener("click", () => void start());
$("find-duplicates").addEventListener("click", () => void start(true));
$("choose").addEventListener("click", choose);
$("folder-picker").addEventListener("close", () => {
  pickerRequest?.abort();
  picking = false;
  paintStatus();
  $("choose").focus();
});
for (const id of ["picker-close", "picker-cancel"]) {
  $(id).addEventListener("click", () => $("folder-picker").close());
}
$("picker-go").addEventListener("click", () => void visitFolder($("picker-path").value));
$("picker-path").addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    event.preventDefault();
    void visitFolder(event.currentTarget.value);
  }
});
$("picker-path").addEventListener("input", () => {
  $("picker-use").disabled = $("picker-path").value !== pickerFolder?.path;
});
$("picker-parent").addEventListener("click", () => {
  if (pickerFolder?.parent) void visitFolder(pickerFolder.parent);
});
$("picker-use").addEventListener("click", () => {
  if (!pickerFolder) return;
  chosenPath = pickerFolder.path;
  renderTargets();
  $("target").value = chosenPath;
  $("folder-picker").close();
});
$("shortcut").addEventListener("click", async () => {
  $("shortcut").disabled = true;
  try { await request("acceso-directo", {}); toast("shortcutReady"); }
  catch { toast("shortcutError"); }
  finally { $("shortcut").disabled = false; }
});
$("target").addEventListener("change", paintStatus);
$("cancel").addEventListener("click", async () => {
  $("cancel").disabled = true;
  try { await request("cancelar", {}); }
  catch { toast("genericError"); }
  finally { $("cancel").disabled = false; }
});
$("exit").addEventListener("click", async () => {
  if (closed) return;
  try {
    await request("salir", {});
    closed = true;
    disconnectBrowserSession();
    clearTimeout(statusTimer);
    pendingView?.abort();
    status = { phase: "idle", revision: 0 };
    $("shortcut").hidden = true;
    paintStatus();
    paintSummary();
  } catch { toast("genericError"); }
});
$("theme").addEventListener("click", () => {
  theme = theme === "dark" ? "light" : "dark";
  preferences.write("theme", theme);
  translate();
  paintStatus();
});
$("motion").addEventListener("click", () => {
  if (waitingMode === "game") gamePaused = !gamePaused;
  else paused = !paused;
  updateMotionControl();
});
$("restart-game").addEventListener("click", () => game?.reset());
for (const button of document.querySelectorAll("[data-mode]")) {
  button.addEventListener("click", () => void chooseWaitingMode(button.dataset.mode));
}
motionPreference.addEventListener("change", updateMotionControl);
document.addEventListener("visibilitychange", updateMotionControl);
for (const button of document.querySelectorAll("[data-lang]")) {
  button.addEventListener("click", () => {
    if (language === button.dataset.lang) return;
    language = button.dataset.lang;
    preferences.write("language", language);
    translate();
    renderTargets();
    displayGameScore();
    updateMotionControl();
    paintStatus();
    paintSummary();
    void loadView();
  });
}
new ResizeObserver(() => { if (view === "map" && !$("map-panel").hidden) renderTiles(); }).observe($("treemap"));

async function initialize() {
  translate();
  try {
    const [configuration, previous] = await Promise.all([request("configuracion"), request("estado")]);
    config = configuration;
    $("shortcut").hidden = !config.canInstall;
    if (config.version) {
      $("release-version").textContent = "File Storage " + config.version;
      $("release-version").hidden = false;
    }
    chosenPath = previous.path ?? "";
    renderTargets();
    if (chosenPath) $("target").value = chosenPath;
    acceptState(previous);
    if (isWorking()) statusTimer = setTimeout(poll, 350);
  } catch { feedback("disconnected", true); }
}

function connectBrowserSession() {
  if (!closed && !browserSession) browserSession = new EventSource("/api/sesion");
}

function disconnectBrowserSession() {
  browserSession?.close();
  browserSession = null;
}

window.addEventListener("pagehide", disconnectBrowserSession);
window.addEventListener("pageshow", connectBrowserSession);
connectBrowserSession();
void initialize();
