package browserpanel

import (
	"encoding/json"
	"fmt"
)

const preloadErrorScript = `(() => {
  if (window.__piggyErrInit) return;
  window.__piggyErrInit = true;
  const max = 80;
  const list = [];
  const push = (level, message, source) => {
    const msg = String(message || "").trim();
    if (!msg) return;
    list.push({
      level,
      message: msg.length > 600 ? msg.slice(0, 599) + "…" : msg,
      timestamp: Date.now(),
      ...(source ? { source: String(source) } : {}),
    });
    if (list.length > max) list.splice(0, list.length - max);
  };
  const fmt = (args) => Array.from(args).map((a) => {
    if (a instanceof Error) return a.stack || a.message || String(a);
    if (typeof a === "object" && a !== null) {
      try { return JSON.stringify(a); } catch { return String(a); }
    }
    return String(a);
  }).join(" ");
  const origErr = console.error;
  console.error = function (...args) {
    push("error", fmt(args));
    return origErr.apply(this, args);
  };
  const origWarn = console.warn;
  console.warn = function (...args) {
    push("warn", fmt(args));
    return origWarn.apply(this, args);
  };
  window.addEventListener("error", (ev) => {
    const src = ev.filename ? ev.filename + ":" + ev.lineno : "";
    push("error", ev.error?.stack || ev.message || "Uncaught error", src);
  });
  window.addEventListener("unhandledrejection", (ev) => {
    const r = ev.reason;
    push("error", r instanceof Error ? (r.stack || r.message) : String(r), "unhandledrejection");
  });
  if (typeof window.fetch === "function") {
    const origFetch = window.fetch.bind(window);
    window.fetch = async function (input, init) {
      const url = typeof input === "string" ? input : (input && input.url) || "";
      try {
        const res = await origFetch(input, init);
        if (res && res.status >= 400) {
          push("network", "HTTP " + res.status + " " + res.statusText + " " + url, url);
        }
        return res;
      } catch (err) {
        push("network", "Fetch failed: " + (err?.message || String(err)) + " " + url, url);
        throw err;
      }
    };
  }
  window.__piggyReadErrors = (clear) => {
    const copy = list.slice();
    if (clear) list.length = 0;
    return { entries: copy, count: copy.length };
  };
})();`

type pageActionParams struct {
	Op       string `json:"op"`
	Action   string `json:"action,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Selector string `json:"selector,omitempty"`
	Text     string `json:"text,omitempty"`
	Key      string `json:"key,omitempty"`
	Enter    bool   `json:"enter,omitempty"`
	DeltaY   int    `json:"deltaY,omitempty"`
	Clear    bool   `json:"clear,omitempty"`
	Timeout  int    `json:"timeoutMs,omitempty"`
}

func buildActionScript(p pageActionParams) string {
	raw, _ := json.Marshal(p)
	return fmt.Sprintf(`(async () => {
  const a = %s;
  const refs = window.__piggyRefs || (window.__piggyRefs = { next: 0, ids: new WeakMap(), els: new Map() });
  const deadline = Date.now() + (a.timeoutMs > 0 ? a.timeoutMs : 10000);
  const pause = () => new Promise((r) => setTimeout(r, 50));
  const visible = (el) => {
    if (!el || !el.isConnected) return false;
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden" || cs.opacity === "0") return false;
    const r = el.getBoundingClientRect();
    return r.width > 0 || r.height > 0;
  };
  const find = async (needVisible) => {
    for (;;) {
      let el = null;
      if (a.ref) {
        const wr = refs.els.get(a.ref);
        if (!wr) throw new Error("no ref " + a.ref + " on this page: take a browser_snapshot first");
        el = wr.deref();
        if (!el || !el.isConnected) throw new Error("ref " + a.ref + " is gone from the page: take a new browser_snapshot");
      } else if (a.selector) {
        el = document.querySelector(a.selector);
      }
      if (el && (!needVisible || visible(el))) return el;
      if (Date.now() > deadline) {
        if (a.ref) throw new Error("ref " + a.ref + " is not visible");
        throw new Error((el ? "element not visible: " : "no element matches: ") + a.selector);
      }
      await pause();
    }
  };
  const readErrors = (clear) => {
    if (typeof window.__piggyReadErrors === "function") return window.__piggyReadErrors(Boolean(clear));
    return { entries: [], count: 0 };
  };
  const fire = (el, type, init) => el.dispatchEvent(new Event(type, { bubbles: true, cancelable: true, composed: true, ...init }));
  const mouse = (el, type, init) => {
    const r = el.getBoundingClientRect();
    const o = { bubbles: true, cancelable: true, composed: true, view: window, button: 0,
      clientX: r.left + r.width / 2, clientY: r.top + r.height / 2, ...init };
    if (type.startsWith("pointer")) return el.dispatchEvent(new PointerEvent(type, { pointerId: 1, pointerType: "mouse", isPrimary: true, ...o }));
    return el.dispatchEvent(new MouseEvent(type, o));
  };
  const pressKey = (el, keyName) => {
    const code = keyName === "Enter" ? "Enter" : keyName === "Escape" ? "Escape" : keyName === "Tab" ? "Tab" : keyName;
    const kc = keyName === "Enter" ? 13 : keyName === "Escape" ? 27 : keyName === "Tab" ? 9 : 0;
    const o = { key: keyName, code, keyCode: kc, which: kc, bubbles: true, cancelable: true, composed: true };
    el.dispatchEvent(new KeyboardEvent("keydown", o));
    if (keyName === "Enter") el.dispatchEvent(new KeyboardEvent("keypress", { ...o, charCode: 13 }));
    el.dispatchEvent(new KeyboardEvent("keyup", o));
  };
  const setFieldValue = (el, val, replace) => {
    const next = replace ? val : (el.value || "") + val;
    const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    const desc = Object.getOwnPropertyDescriptor(proto, "value");
    if (desc && desc.set) desc.set.call(el, next);
    else el.value = next;
    fire(el, "input");
    fire(el, "change");
  };
  const snapshot = (top) => {
    for (const [id, wr] of refs.els) if (!wr.deref()) refs.els.delete(id);
    const refOf = (el) => {
      let id = refs.ids.get(el);
      if (!id) {
        id = "e" + ++refs.next;
        refs.ids.set(el, id);
        refs.els.set(id, new WeakRef(el));
      }
      return id;
    };
    const norm = (s) => (s || "").replace(/\s+/g, " ").trim();
    const quote = (s, n) => JSON.stringify(s.length > n ? s.slice(0, n - 1) + "…" : s);
    const tags = {
      BUTTON: "button", SUMMARY: "button", UL: "list", OL: "list", LI: "listitem",
      NAV: "navigation", MAIN: "main", ASIDE: "complementary", ARTICLE: "article", DIALOG: "dialog",
      HEADER: "banner", FOOTER: "contentinfo", FORM: "form", SECTION: "region", TABLE: "table",
      TR: "row", TD: "cell", TH: "columnheader", TEXTAREA: "textbox", OPTION: "option",
    };
    const inputs = {
      button: "button", submit: "button", reset: "button", checkbox: "checkbox",
      radio: "radio", range: "slider", number: "spinbutton", search: "searchbox",
    };
    const interactive = new Set(["button", "link", "textbox", "searchbox", "checkbox", "radio", "combobox", "listbox", "slider", "spinbutton", "switch", "tab", "menuitem", "option"]);
    const roleOf = (el) => {
      const r = (el.getAttribute("role") || "").trim().split(/\s+/)[0];
      if (r && r !== "none" && r !== "presentation") return r;
      const t = el.tagName;
      if (t === "INPUT") return el.type === "hidden" ? "" : (inputs[el.type] || "textbox");
      if (t === "SELECT") return "combobox";
      if (t === "A") return el.hasAttribute("href") ? "link" : "";
      if (t === "IMG") return el.getAttribute("alt") ? "img" : "";
      if (/^H[1-6]$/.test(t)) return "heading";
      if (el.isContentEditable && !(el.parentElement && el.parentElement.isContentEditable)) return "textbox";
      if (tags[t]) return tags[t];
      if (el.hasAttribute("onclick") || (el.hasAttribute("tabindex") && el.tabIndex >= 0)) return "button";
      const parent = el.parentElement;
      if (getComputedStyle(el).cursor === "pointer" && !(parent && getComputedStyle(parent).cursor === "pointer")) return "button";
      return "";
    };
    const nameOf = (el) => {
      const aria = norm(el.getAttribute("aria-label"));
      if (aria) return aria;
      if (el.tagName === "IMG") return norm(el.getAttribute("alt"));
      if (el.id) {
        const lbl = document.querySelector('label[for="' + CSS.escape(el.id) + '"]');
        if (lbl) return norm(lbl.innerText || lbl.textContent);
      }
      if (el instanceof HTMLInputElement && (el.type === "button" || el.type === "submit" || el.type === "reset")) {
        return norm(el.value);
      }
      if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
        return norm(el.placeholder || el.name || "");
      }
      return norm(el.innerText || el.textContent || el.getAttribute("title") || "");
    };
    const secret = (el) => el.type === "password" || /password|one-time-code|cc-(number|csc)/.test(el.autocomplete || "");
    const lines = [];
    const maxLines = 320;
    const walk = (node, depth) => {
      if (lines.length >= maxLines || !node) return;
      if (node.nodeType === 3) {
        const t = norm(node.nodeValue);
        if (t) lines.push("  ".repeat(depth) + "text " + quote(t, 120));
        return;
      }
      if (node.nodeType !== 1) return;
      if (node.hasAttribute("data-piggy-picker")) return;
      const tag = node.tagName;
      if (tag === "SCRIPT" || tag === "STYLE" || tag === "NOSCRIPT" || tag === "TEMPLATE") return;
      if (!visible(node)) return;
      const role = roleOf(node);
      if (role) {
        const name = nameOf(node);
        const parts = [role];
        if (name) parts.push(quote(name, 90));
        if (node instanceof HTMLInputElement && (node.type === "checkbox" || node.type === "radio")) {
          parts.push(node.checked ? "[checked]" : "[unchecked]");
        } else if ((node instanceof HTMLInputElement || node instanceof HTMLTextAreaElement) && node.value) {
          parts.push(secret(node) ? "[filled]" : "value=" + quote(node.value, 60));
        }
        if (node.disabled) parts.push("[disabled]");
        if (interactive.has(role)) parts.push("[ref=" + refOf(node) + "]");
        lines.push("  ".repeat(depth) + "- " + parts.join(" "));
        if (role === "button" || role === "link" || role === "heading" || role === "img" || role === "textbox" || role === "combobox") return;
        for (const ch of node.childNodes) walk(ch, depth + 1);
        return;
      }
      for (const ch of node.childNodes) walk(ch, depth);
    };
    walk(top, 0);
    if (lines.length >= maxLines) lines.push("... (truncated)");
    return lines.join("\n");
  };

  if (a.op === "console") {
    return readErrors(a.clear);
  }
  if (a.op === "snapshot") {
    const top = a.selector ? await find(false) : (document.body || document.documentElement);
    return {
      snapshot: snapshot(top),
      errors: readErrors(false).entries,
    };
  }
  if (a.op === "wait") {
    if (a.text) {
      for (;;) {
        const body = (document.body && (document.body.innerText || document.body.textContent)) || "";
        if (body.includes(a.text)) return { matched: true };
        if (Date.now() > deadline) return { matched: false };
        await pause();
      }
    }
    if (a.ref || a.selector) {
      try {
        await find(true);
        return { matched: true };
      } catch {
        return { matched: false };
      }
    }
    return { matched: true };
  }
  if (a.op === "act") {
    if (a.action === "scroll") {
      const dy = typeof a.deltaY === "number" && a.deltaY !== 0 ? a.deltaY : 400;
      if (a.ref || a.selector) {
        const el = await find(true);
        el.scrollBy({ top: dy, behavior: "instant" });
      } else {
        window.scrollBy({ top: dy, behavior: "instant" });
      }
      return { output: "scrolled " + dy + "px" };
    }
    const el = await find(true);
    el.scrollIntoView({ block: "center", inline: "center" });
    if (a.action === "hover") {
      mouse(el, "pointerover");
      mouse(el, "mouseover");
      mouse(el, "pointermove");
      mouse(el, "mousemove");
      return { output: "hovered" };
    }
    if (a.action === "click") {
      mouse(el, "pointerdown");
      mouse(el, "mousedown");
      if (typeof el.focus === "function") el.focus();
      mouse(el, "pointerup");
      mouse(el, "mouseup");
      if (typeof el.click === "function") el.click();
      else mouse(el, "click");
      return { output: "clicked" };
    }
    if (a.action === "type" || a.action === "fill") {
      if (typeof el.focus === "function") el.focus();
      const replace = a.action === "fill";
      if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
        setFieldValue(el, a.text || "", replace);
      } else if (el.isContentEditable) {
        el.textContent = replace ? (a.text || "") : (el.textContent || "") + (a.text || "");
        fire(el, "input");
      } else {
        throw new Error("target element is not editable");
      }
      if (a.enter) pressKey(el, "Enter");
      return { output: a.action + " done" };
    }
    if (a.action === "press") {
      if (typeof el.focus === "function") el.focus();
      pressKey(el, a.key || "Enter");
      return { output: "pressed " + (a.key || "Enter") };
    }
    throw new Error("unknown action: " + a.action);
  }
  throw new Error("unknown op: " + a.op);
})()`, string(raw))
}

const elementPickerScript = `(() => new Promise((resolve) => {
  if (window.__piggyCancelPick) window.__piggyCancelPick();
  const box = document.createElement("div");
  box.setAttribute("data-piggy-picker", "1");
  Object.assign(box.style, {
    position: "fixed", pointerEvents: "none", zIndex: "2147483647",
    border: "2px solid #5E6AD2", background: "rgba(94, 106, 210, 0.12)",
    borderRadius: "4px", display: "none", boxSizing: "border-box",
  });
  const tag = document.createElement("div");
  tag.setAttribute("data-piggy-picker", "1");
  Object.assign(tag.style, {
    position: "fixed", pointerEvents: "none", zIndex: "2147483647",
    background: "#18191E", color: "#F3F4F6", fontSize: "11px",
    fontFamily: "ui-monospace, monospace", padding: "2px 6px", borderRadius: "4px",
    display: "none", maxWidth: "320px", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap",
  });
  document.documentElement.appendChild(box);
  document.documentElement.appendChild(tag);

  const selectorFor = (el) => {
    if (el.id) return "#" + CSS.escape(el.id);
    const parts = [];
    let cur = el;
    for (let depth = 0; cur && cur.nodeType === 1 && depth < 4; depth++) {
      let s = cur.tagName.toLowerCase();
      if (cur.classList && cur.classList.length > 0) {
        s += "." + Array.from(cur.classList).slice(0, 2).map((c) => CSS.escape(c)).join(".");
      }
      parts.unshift(s);
      if (cur.id) { parts[0] = "#" + CSS.escape(cur.id); break; }
      cur = cur.parentElement;
    }
    return parts.join(" > ");
  };

  let hovered = null;
  const cleanup = () => {
    window.removeEventListener("mousemove", onMove, true);
    window.removeEventListener("click", onClick, true);
    window.removeEventListener("keydown", onKey, true);
    box.remove();
    tag.remove();
    window.__piggyCancelPick = null;
  };
  const finish = (val) => { cleanup(); resolve(val); };
  window.__piggyCancelPick = () => finish(null);

  const onMove = (ev) => {
    const el = document.elementFromPoint(ev.clientX, ev.clientY);
    if (!el || el.hasAttribute("data-piggy-picker")) return;
    hovered = el;
    const r = el.getBoundingClientRect();
    box.style.display = "block";
    box.style.left = r.left + "px";
    box.style.top = r.top + "px";
    box.style.width = r.width + "px";
    box.style.height = r.height + "px";
    tag.style.display = "block";
    tag.textContent = selectorFor(el);
    tag.style.left = Math.max(4, Math.min(r.left, window.innerWidth - 220)) + "px";
    tag.style.top = (r.top > 24 ? r.top - 22 : r.bottom + 4) + "px";
  };
  const onClick = (ev) => {
    ev.preventDefault();
    ev.stopPropagation();
    const el = hovered || document.elementFromPoint(ev.clientX, ev.clientY);
    if (!el || el.hasAttribute("data-piggy-picker")) { finish(null); return; }
    const sel = selectorFor(el);
    const r = el.getBoundingClientRect();
    const cs = getComputedStyle(el);
    const txt = (el.innerText || el.textContent || "").replace(/\s+/g, " ").trim().slice(0, 240);
    const lines = [
      "tag: <" + el.tagName.toLowerCase() + ">",
      "selector: " + sel,
      "rect: " + Math.round(r.width) + "x" + Math.round(r.height) + " at (" + Math.round(r.left) + "," + Math.round(r.top) + ")",
      "style: color=" + cs.color + "; background=" + cs.backgroundColor + "; font=" + cs.fontSize + "/" + cs.fontWeight,
    ];
    if (txt) lines.push("text: " + txt);
    finish({ selector: sel, summary: lines.join("\n"), url: location.href });
  };
  const onKey = (ev) => {
    if (ev.key === "Escape") {
      ev.preventDefault();
      ev.stopPropagation();
      finish(null);
    }
  };
  window.addEventListener("mousemove", onMove, true);
  window.addEventListener("click", onClick, true);
  window.addEventListener("keydown", onKey, true);
}))()`
