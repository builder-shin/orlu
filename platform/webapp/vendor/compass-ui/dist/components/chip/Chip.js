import { jsxs as A, jsx as c } from "react/jsx-runtime";
import { useContext as I } from "react";
import __M from "@orlu/compass-icons/components/close-circle.js";const M=__M&&__M.default?__M.default:__M;
import D from "../icon/Icon.js";
import k from "../user-avatar/UserAvatar.js";
import { toKebab as w } from "../../utils/string.js";
import { ChipGroupContext as L, activateChip as N } from "./ChipGroup.js";
import o from "./Chip.module.scss.js";
const H = {
  small: "10",
  medium: "12",
  large: "16"
}, j = {
  small: "12",
  medium: "16",
  large: "20"
};
function T(t) {
  return typeof t == "string" || typeof t == "number" ? String(t).trim() : Array.isArray(t) ? t.map(T).filter(Boolean).join(" ") : "";
}
function z(t) {
  var r;
  const s = (b, h) => {
    let n = b;
    for (; n; ) {
      if (n instanceof HTMLElement && n.dataset.chip != null || n instanceof HTMLInputElement || n instanceof HTMLTextAreaElement)
        return n;
      n = h === "next" ? n.nextElementSibling : n.previousElementSibling;
    }
    return null;
  }, l = t.parentElement, u = l == null ? void 0 : l.nextElementSibling, m = u instanceof HTMLInputElement || u instanceof HTMLTextAreaElement ? u : null;
  return s(t.nextElementSibling, "next") ?? s(t.previousElementSibling, "previous") ?? m ?? (l == null ? void 0 : l.querySelector("input, textarea")) ?? ((r = l == null ? void 0 : l.parentElement) == null ? void 0 : r.querySelector("input, textarea")) ?? null;
}
function $({
  children: t,
  size: s = "medium",
  compact: l = !1,
  leadingIcon: u,
  leadingAvatar: m,
  onRemove: r,
  error: b = !1,
  colored: h = !1,
  className: n = "",
  ...i
}) {
  const x = I(L), y = H[s], g = j[s], f = T(t), E = i["aria-label"] ?? (r != null && f !== "" ? `${f}. Press Delete to remove.` : f !== "" ? f : void 0), d = r != null, S = (e) => {
    const p = e.currentTarget.closest("[data-chip]"), a = p instanceof HTMLElement ? z(p) : null, v = e.currentTarget;
    r == null || r(e), window.setTimeout(() => {
      v.isConnected || a == null || a.isConnected && (a.dataset.chip != null ? N(a) : a.focus({ focusVisible: !0 }));
    }, 0);
  }, C = [
    o.chip,
    o[`chip--size-${w(s)}`],
    l && o["chip--compact"],
    b && o["chip--error"],
    h && o["chip--colored"],
    n
  ].filter(Boolean).join(" "), _ = (e) => {
    var p, a;
    (p = i.onKeyDown) == null || p.call(i, e), !(x || !d || e.defaultPrevented) && (e.key === "Delete" || e.key === "Backspace" || e.key === "Enter" || e.key === " ") && (e.preventDefault(), (a = e.currentTarget.querySelector("[data-chip-remove]")) == null || a.click());
  };
  return /* @__PURE__ */ A(
    "div",
    {
      className: C,
      ...i,
      role: d ? "button" : i.role,
      tabIndex: d ? x ? -1 : 0 : i.tabIndex,
      "aria-label": d ? E : i["aria-label"],
      "data-chip": "",
      onKeyDown: _,
      children: [
        m != null ? /* @__PURE__ */ c("span", { className: o["chip__avatar-slot"], children: /* @__PURE__ */ c(
          k,
          {
            src: m.src,
            alt: m.alt,
            size: g
          }
        ) }) : u != null ? /* @__PURE__ */ c("span", { className: o["chip__icon-slot"], "aria-hidden": !0, children: /* @__PURE__ */ c(D, { glyph: u, size: y }) }) : null,
        /* @__PURE__ */ c("span", { className: o.chip__label, children: t }),
        r != null ? /* @__PURE__ */ c(
          "button",
          {
            type: "button",
            className: o.chip__remove,
            "data-chip-remove": "",
            tabIndex: -1,
            "aria-hidden": !0,
            onMouseDown: (e) => {
              e.preventDefault();
            },
            onClick: S,
            children: /* @__PURE__ */ c(M, { size: Number(y), "aria-hidden": !0 })
          }
        ) : null
      ]
    }
  );
}
export {
  $ as default
};
//# sourceMappingURL=Chip.js.map
