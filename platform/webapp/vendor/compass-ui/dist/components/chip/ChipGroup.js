import { jsx as b } from "react/jsx-runtime";
import { useRef as I, useLayoutEffect as k, createContext as C } from "react";
import A from "./ChipGroup.module.scss.js";
const w = C(!1);
function f(o) {
  return [...o.querySelectorAll("[data-chip]")];
}
function L(o) {
  const i = o.closest('[role="toolbar"]');
  i && f(i).forEach((a) => {
    a.tabIndex = a === o ? 0 : -1;
  }), o.focus({ focusVisible: !0 });
}
function H({
  children: o,
  className: i = "",
  disabled: a = !1,
  onKeyDown: u,
  onFocus: h,
  ...x
}) {
  const d = I(null);
  k(() => {
    const r = d.current;
    if (r == null) return;
    const e = f(r);
    if (e.length === 0) return;
    if (a) {
      e.forEach((t) => {
        t.tabIndex = -1;
      });
      return;
    }
    const n = e.find((t) => t === document.activeElement);
    if (n != null) {
      e.forEach((t) => {
        t.tabIndex = t === n ? 0 : -1;
      });
      return;
    }
    e.some((t) => t.tabIndex === 0) || (e[0].tabIndex = 0, e.slice(1).forEach((t) => {
      t.tabIndex = -1;
    }));
  }, [o, a]);
  const v = (r) => {
    if (h == null || h(r), a) return;
    const e = r.target;
    if (!(e instanceof HTMLElement)) return;
    const n = e.closest("[data-chip]"), t = r.currentTarget;
    n == null || !t.contains(n) || f(t).forEach((c) => {
      c.tabIndex = c === n ? 0 : -1;
    });
  }, E = (r) => {
    if (u == null || u(r), r.defaultPrevented || a) return;
    const e = d.current;
    if (e == null) return;
    const n = f(e);
    if (n.length === 0) return;
    const t = document.activeElement;
    if (!(t instanceof HTMLElement) || !e.contains(t)) return;
    const c = t.closest("[data-chip]"), p = n.findIndex((s) => s === c);
    if (p < 0) return;
    const l = (s) => {
      const m = n[Math.max(0, Math.min(n.length - 1, s))];
      m != null && (r.preventDefault(), L(m));
    };
    switch (r.key) {
      case "ArrowRight":
      case "ArrowDown":
        l(p + 1);
        break;
      case "ArrowLeft":
      case "ArrowUp":
        l(p - 1);
        break;
      case "Home":
        l(0);
        break;
      case "End":
        l(n.length - 1);
        break;
      case "Delete":
      case "Backspace":
      case "Enter":
      case " ": {
        const s = c == null ? void 0 : c.querySelector("[data-chip-remove]");
        s != null && !s.disabled && (r.preventDefault(), s.click());
        break;
      }
    }
  }, g = [A["chip-group"], i].filter(Boolean).join(" ");
  return /* @__PURE__ */ b(w.Provider, { value: !0, children: /* @__PURE__ */ b(
    "div",
    {
      ...x,
      ref: d,
      className: g,
      role: "toolbar",
      "aria-orientation": "horizontal",
      "aria-disabled": a || void 0,
      onKeyDown: E,
      onFocus: v,
      children: o
    }
  ) });
}
export {
  w as ChipGroupContext,
  L as activateChip,
  H as default
};
//# sourceMappingURL=ChipGroup.js.map
