"use strict";

const I18N = {
  en: null /* HTML ships in English; EN is the baseline in the DOM */,
  ru: {
    title: "Компьютерные сети (2019) — мастерская в браузере",
    sub: "Байтовые лаборатории — без установки Go: кодексы TLV и TFTP ниже скомпилированы в WebAssembly из тех же исходников репозитория.",
    loading: "движок: загрузка…",
    ready: "движок: Go → WebAssembly",
    failed: "движок не загрузился — нужен современный браузер",
    repo: "репозиторий",
    srclink: "исходник",
    tlvh: "TLV-фрейминг",
    tlvd: "Один байт типа, big-endian uint32 длина, затем полезная нагрузка — кадр, на котором ездит каждое сообщение в tlv-client-and-server.",
    encode: "Кодирование",
    payload: "Полезная нагрузка",
    asString: "tlv.String",
    asBinary: "tlv.Binary",
    build: "Собрать кадр",
    decode: "Декодирование",
    hexin: "Кадр (hex)",
    hexin2: "Дейтаграмма (hex)",
    parse: "Разобрать",
    parse2: "Размаршалить",
    f_type: "тип",
    f_length: "длина",
    f_value: "значение",
    f_read: "прочитано байт",
    tftph: "Форматы пакетов TFTP",
    tftpd: "RRQ / DATA / ACK / ERROR в том виде, в каком их собирает MarshalBinary из лабораторной — включая причуды вроде предварительного инкремента номера блока.",
    buildh: "Собрать пакет",
    build2: "Маршаллинг",
    kind: "Пакет",
    filename: "Имя файла",
    mode: "Режим",
    block: "Блок (до инкремента)",
    blockn: "Номер блока",
    chunk: "Текст полезной нагрузки",
    errcode: "Код ошибки",
    msg: "Сообщение",
    parseh: "Разбор сырых байт",
    "l-type": "тип", "l-len": "длина", "l-payload": "нагрузка",
    "l-op": "опкод", "l-block": "блок", "l-errcode": "код",
    "l-fn": "файл", "l-mode": "режим", "l-msg": "текст", "l-nul": "NUL",
    labsh: "Остальные лаборатории",
    labsp: "Сетевые сокеты в браузерной песочнице недоступны; всё остальное — одна команда. Таблица зеркалит README репозитория.",
    readme: "README (EN)",
    readmeru: "README (RU)",
    total: "всего байт",
    note: "замечание",
    error: "ошибка",
    ok: "разобрано",
    switchLang: "English",
    labs: [
      ["tcp-client-and-server", "Go", "сокет-упражнения 01–09: listen/accept, дедлайны, heartbeat, TeeReader", "go test ./tcp-client-and-server/..."],
      ["tcp-proxy", "Go", "двунаправленный TCP-ретранслятор", "go test ./tcp-proxy/..."],
      ["udp-client-and-server", "Go", "UDP echo + несколько параллельных отправителей", "go test ./udp-client-and-server/..."],
      ["tftp-client-and-server", "Go", "TFTP-сервер: RRQ/ACK/DATA/ERR, checksum, lock-step", "go run ./cmd/tftp-server -p <файл>"],
      ["tlv-client-and-server", "Go", "TLV-фрейминг, два типа нагрузки за одним интерфейсом", "go test ./tlv-client-and-server/..."],
      ["http-clients", "Go", "десять HTTP-демонстраций-тестов (httptest, без интернета)", "go test ./http-clients/..."],
      ["kv-store-service", "Go", "REST key-value с журналом транзакций и replay при старте", "go run . + curl"],
      ["http-client-web-crawler", "Java", "Swing-краулер: список серверов, упомянутых на сайте", "движок — секция 3 выше; UI: javac + java"],
      ["ftp-client", "C#", "обозреватель дерева каталогов FTP (WinForms)", "парсер LIST — цех C# (кнопка сверху)"],
      ["smtp-client", "C#", "отправщик SMTP: несколько получателей, вложение (WinForms)", "MIME-конструктор — цех C# (кнопка сверху)"],
    ],
    colNames: ["лаборатория", "стек", "что внутри", "проверка"],
  },
};

const EN = captureEN();
const ENGINE_TEXT = {
  loading: { en: "engine: loading…", ru: I18N.ru.loading },
  ok: { en: "engine: Go → WebAssembly", ru: I18N.ru.ready },
  bad: { en: "engine failed — a modern browser is required", ru: I18N.ru.failed },
};
let engineState = "loading";

const I18N_EXTRA = {
  javah: { en: "Java web crawler engine", ru: "Движок Java-краулера" },
  javap: { en: "The crawler's parsing regexes, running as JavaScript compiled from the same WebcrawlingParsing.java (TeaVM). Browsers cannot fetch arbitrary sites (CORS), so paste page HTML instead: you get the title, every resolved link, and the linked hosts — the same output the Swing app shows.",
           ru: "Регэкспрешны краулера исполняются как JavaScript, скомпилированный из того же WebcrawlingParsing.java (TeaVM). Браузер не может качать произвольные сайты (CORS), поэтому вставьте HTML страницы: получите заголовок, все разрешённые ссылки и хосты — тот же вывод, что у Swing-приложения." },
  baseu: { en: "Base URL", ru: "Базовый URL" },
  htmlin: { en: "Page HTML", ru: "HTML страницы" },
  runparse: { en: "Crawl this page", ru: "Обработать страницу" },
  resulth: { en: "Result", ru: "Результат" },
  csharpbtn: { en: "C# workshop", ru: "Цех C#" },
  f_title: { en: "title", ru: "заголовок" },
  f_links: { en: "links", ru: "ссылки" },
  f_hosts: { en: "hosts", ru: "хосты" },
  javawait: { en: "Java engine still loading…", ru: "Java-движок ещё загружается…" },
};
let lang = localStorage.getItem("lang") || "en";

function captureEN() {
  const map = {};
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    map[el.dataset.i18n] = el.textContent;
  });
  return map;
}

function applyLang() {
  document.documentElement.lang = lang;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    const k = el.dataset.i18n;
    const v = tr(k);
    if (v != null) el.textContent = v;
  });
  document.getElementById("lang").textContent = lang === "ru" ? "English" : "Русский";
  renderLabs();
  setEngine(engineState);
}

function tr(k) {
  if (I18N_EXTRA[k]) return I18N_EXTRA[k][lang];
  const dict = lang === "ru" ? I18N.ru : EN;
  return dict[k] ?? EN[k];
}

document.getElementById("lang").addEventListener("click", () => {
  lang = lang === "ru" ? "en" : "ru";
  localStorage.setItem("lang", lang);
  applyLang();
});

/* ---------- wasm bootstrap ---------- */

function setEngine(state) {
  engineState = state;
  const el = document.getElementById("engine");
  el.className = "pill " + (state === "ok" ? "ok" : state === "bad" ? "bad" : "wait");
  el.removeAttribute("data-i18n");
  el.textContent = ENGINE_TEXT[state][lang];
}

async function bootWasm() {
  if (typeof Go === "undefined") { setEngine("bad"); return; }
  const go = new Go();
  try {
    const result = await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
    go.run(result.instance);
  } catch (e) {
    try {
      const buf = await (await fetch("main.wasm")).arrayBuffer();
      const result = await WebAssembly.instantiate(buf, go.importObject);
      go.run(result.instance);
    } catch (e2) { setEngine("bad"); return; }
  }
  // main() sets netlabs and calls onNetlabsReady; give the event loop a tick
  await new Promise((res) => setTimeout(res, 50));
  if (window.netlabs) setEngine("ok");
  else setEngine("bad");
}

window.onNetlabsReady = () => {
  setEngine("ok");
  window.dispatchEvent(new Event("netlabs-ready"));
};

// ?selftest=1 — headless acceptance: drive both labs through the wasm bridge
// and print a machine-checkable line (used by CI-less smoke checks).
window.addEventListener("netlabs-ready", maybeSelftest);
async function maybeSelftest() {
  if (!new URLSearchParams(location.search).has("selftest")) return;
  await new Promise((res) => setTimeout(res, 100));
  const out = [];
  try {
    const enc = JSON.parse(window.netlabs.tlvEncode("hi", "string"));
    out.push(enc.hex === "02000000026869" ? "TLV-encode PASS" : "TLV-encode FAIL " + enc.hex);
    const dec = JSON.parse(window.netlabs.tlvDecode(enc.hex));
    out.push(dec.ok && dec.value === "hi" ? "TLV-decode PASS" : "TLV-decode FAIL " + dec.error);
    const ack = JSON.parse(window.netlabs.tftpBuild(JSON.stringify({ kind: "ack", block: 3 })));
    out.push(ack.hex === "00040003" ? "ACK PASS" : "ACK FAIL " + ack.hex);
    const rrq = JSON.parse(window.netlabs.tftpBuild(JSON.stringify({ kind: "rrq", filename: "payload.png", mode: "octet" })));
    const parsed = JSON.parse(window.netlabs.tftpParse(rrq.hex));
    out.push(parsed.ok && parsed.fields.filename === "payload.png" ? "RRQ PASS" : "RRQ FAIL " + (parsed.error || JSON.stringify(parsed.fields)));
    const data = JSON.parse(window.netlabs.tftpBuild(JSON.stringify({ kind: "data", block: 0, payload: "chunk-of-the-file" })));
    const dp = JSON.parse(window.netlabs.tftpParse(data.hex));
    out.push(dp.ok && dp.fields.block === "1" && dp.fields.payload === "chunk-of-the-file" ? "DATA PASS" : "DATA FAIL " + (dp.error || JSON.stringify(dp.fields)));
  } catch (e) {
    out.push("EXCEPTION " + e);
  }
  try {
    if (window.netlabsJava) {
      const cases = await (await fetch("expected.json")).json();
      let ok = true;
      for (const tc of cases) {
        const html = await (await fetch("fixtures/" + tc.fixture)).text();
        if (window.netlabsJava.parse(tc.base, html) !== JSON.stringify(tc.out)) { ok = false; out.push("JAVA-" + tc.fixture + " FAIL"); }
      }
      if (ok) out.push("JAVA-GOLDEN PASS (" + cases.length + ")");
    } else {
      out.push("JAVA engine absent");
    }
  } catch (e) {
    out.push("JAVA EXCEPTION " + e);
  }
  const div = document.createElement("pre");
  div.id = "selftest";
  div.textContent = "SELFTEST " + out.join(" | ");
  document.body.appendChild(div);
}

function t(key) { return (lang === "ru" ? I18N.ru : EN)[key] ?? EN[key] ?? key; }

/* ---------- rendering ---------- */

function renderWire(el, data) {
  el.innerHTML = "";
  if (!data.segs) return;
  for (const s of data.segs) {
    const b = document.createElement("span");
    b.className = "byte " + (s.role || "rest");
    b.textContent = s.hex;
    b.title = s.role;
    el.appendChild(b);
  }
  const info = document.createElement("span");
  info.className = "total";
  info.textContent = " · " + t("total") + ": " + data.total;
  el.appendChild(info);
}

function renderNote(el, data) {
  const bits = [];
  if (data.error) bits.push(t("error") + ": " + data.error);
  if (data.note) bits.push(data.note);
  el.textContent = bits.join(" — ");
  el.classList.toggle("bad", Boolean(data.error));
}

function renderFields(el, rows) {
  el.innerHTML = "";
  for (const [k, v] of rows) {
    const dt = document.createElement("dt"); dt.textContent = k;
    const dd = document.createElement("dd"); dd.textContent = v;
    el.append(dt, dd);
  }
}

/* ---------- TLV ---------- */

document.getElementById("tlv-encode").addEventListener("click", () => {
  const mode = document.querySelector("input[name=tlv-mode]:checked").value;
  const data = JSON.parse(window.netlabs.tlvEncode(document.getElementById("tlv-text").value, mode));
  renderWire(document.getElementById("tlv-wire"), data);
  renderNote(document.getElementById("tlv-note"), data);
});

document.getElementById("tlv-decode").addEventListener("click", () => {
  const data = JSON.parse(window.netlabs.tlvDecode(document.getElementById("tlv-hex").value));
  const el = document.getElementById("tlv-out");
  const noteEl = document.getElementById("tlv-note");
  renderNote(elNoteFor("tlv"), data);
  if (!data.ok) { renderFields(el, [[t("error"), data.error]]); return; }
  renderFields(el, [
    [t("f_type"), `${data.typeName} (${data.typeByte})`],
    [t("f_length"), data.length],
    [t("f_value"), data.isText ? data.value : data.valueHex],
    [t("f_read"), data.bytesRead],
  ]);
});

function elNoteFor(id) {
  let n = document.getElementById(id + "-err");
  if (!n) {
    n = document.createElement("div");
    n.id = id + "-err";
    n.className = "note";
    document.getElementById(id).parentElement.appendChild(n);
  }
  return n;
}

/* ---------- TFTP ---------- */

/* ---------- Java crawler (TeaVM engine, loaded alongside the Go one) ---------- */

async function loadJavaEngine() {
  await new Promise((res) => {
    const s = document.createElement("script");
    s.src = "crawler.js";
    s.onload = res;
    s.onerror = res;
    document.head.appendChild(s);
  });
  // TeaVM's UMD bundle exposes the Java entry as window.main; invoking it
  // installs globalThis.netlabsJava (see demo/crawler-java Bridge)
  if (typeof window.main === "function") window.main();
}

async function javaPreset() {
  try {
    const r = await fetch("fixtures/one.html");
    if (r.ok) document.getElementById("java-html").value = await r.text();
  } catch (e) { /* textarea stays editable anyway */ }
}

document.getElementById("java-parse").addEventListener("click", () => {
  const note = document.getElementById("java-note");
  if (!window.netlabsJava) { note.textContent = tr("javawait"); return; }
  note.textContent = "";
  const data = JSON.parse(window.netlabsJava.parse(
    document.getElementById("java-base").value,
    document.getElementById("java-html").value,
  ));
  renderFields(document.getElementById("java-out"), [
    [tr("f_title"), data.title || "—"],
    [tr("f_links") + " (" + data.links.length + ")", data.links.join("\n") || "—"],
    [tr("f_hosts") + " (" + data.hosts.length + ")", data.hosts.join(", ") || "—"],
  ]);
});

const kindSel = document.getElementById("kind");
kindSel.addEventListener("change", () => {
  document.querySelectorAll("[data-k]").forEach((d) => { d.hidden = d.dataset.k !== kindSel.value; });
});

document.getElementById("tftp-build").addEventListener("click", () => {
  const kind = kindSel.value;
  const req = { kind };
  if (kind === "rrq") { req.filename = v("f-filename"); req.mode = v("f-mode"); }
  if (kind === "data") { req.block = +v("f-block"); req.payload = v("f-payload"); }
  if (kind === "ack") { req.block = +v("f-ack-block"); }
  if (kind === "err") { req.code = +v("f-code"); req.message = v("f-message"); }
  const data = JSON.parse(window.netlabs.tftpBuild(JSON.stringify(req)));
  renderWire(document.getElementById("tftp-wire"), data);
  renderNote(document.getElementById("tftp-note"), data);
});

document.getElementById("tftp-parse").addEventListener("click", () => {
  const data = JSON.parse(window.netlabs.tftpParse(document.getElementById("tftp-hex").value));
  const el = document.getElementById("tftp-out");
  renderNote(elNoteFor("tftp-out"), data);
  if (!data.ok) { renderFields(el, [[t("error"), data.error]]); return; }
  const rows = [[t("kind"), data.kind]];
  for (const [k, val] of Object.entries(data.fields)) rows.push([t("f_" + k) !== "f_" + k ? t("f_" + k) : k, val]);
  rows.push(["hex", data.hex]);
  renderFields(el, rows);
  if (data.segs) {
    const w = document.createElement("dd");
    w.colSpan = 2;
    el.parentElement;
    el.after(w);
  }
});

function v(id) { return document.getElementById(id).value; }

/* ---------- labs table ---------- */

function renderLabs() {
  const rows = lang === "ru" ? I18N.ru.labs : LABS_EN;
  const cols = lang === "ru" ? I18N.ru.colNames : COLS_EN;
  const table = document.getElementById("labs-table");
  table.innerHTML = "";
  const thead = document.createElement("tr");
  for (const c of cols) { const th = document.createElement("th"); th.textContent = c; thead.appendChild(th); }
  table.appendChild(thead);
  for (const r of rows) {
    const tr = document.createElement("tr");
    for (const c of r) {
      const td = document.createElement("td");
      if (c.startsWith("go ") || c.startsWith("dotnet") || c.startsWith("javac") || c.startsWith("java ")) td.innerHTML = `<code>${c}</code>`;
      else td.textContent = c;
      tr.appendChild(td);
    }
    table.appendChild(tr);
  }
}

const COLS_EN = ["lab", "stack", "what it holds", "check"];
const LABS_EN = [
  ["tcp-client-and-server", "Go", "socket exercises 01–09: listen/accept, deadlines, heartbeat, TeeReader", "go test ./tcp-client-and-server/..."],
  ["tcp-proxy", "Go", "bidirectional TCP relay", "go test ./tcp-proxy/..."],
  ["udp-client-and-server", "Go", "UDP echo + several concurrent senders", "go test ./udp-client-and-server/..."],
  ["tftp-client-and-server", "Go", "TFTP server: RRQ/ACK/DATA/ERR, checksum, lock-step", "go run ./cmd/tftp-server -p <file>"],
  ["tlv-client-and-server", "Go", "TLV framing, two payload types behind one interface", "go test ./tlv-client-and-server/..."],
  ["http-clients", "Go", "ten HTTP demos-as-tests (httptest, offline)", "go test ./http-clients/..."],
  ["kv-store-service", "Go", "REST key-value with a transaction log replayed on startup", "go run . + curl"],
  ["http-client-web-crawler", "Java", "Swing crawler: remote servers referenced by a site", "engine in section 3 above; UI: javac + java"],
  ["ftp-client", "C#", "FTP directory-tree browser (WinForms)", "LIST parser — C# workshop (button above)"],
  ["smtp-client", "C#", "SMTP sender: multiple recipients, attachment (WinForms)", "MIME builder — C# workshop (button above)"],
];

/* ---------- init ---------- */

applyLang();
bootWasm();
loadJavaEngine().then(javaPreset);
