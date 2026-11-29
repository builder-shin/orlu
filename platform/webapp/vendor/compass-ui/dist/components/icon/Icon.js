import { jsx as n } from "react/jsx-runtime";
import c, { useContext as m, createContext as f } from "react";
import __S from "@orlu/compass-icons/components/emoticon-happy-outline.js";const S=__S&&__S.default?__S.default:__S;
import e from "./Icon.module.scss.js";
const C = {
  10: 12,
  12: 14,
  16: 18,
  20: 24,
  24: 28,
  28: 32,
  32: 36,
  40: 48,
  52: 60,
  64: 72,
  104: 120
}, _ = f(null), x = () => m(_), I = {
  10: e["icon--size-10"],
  12: e["icon--size-12"],
  16: e["icon--size-16"],
  20: e["icon--size-20"],
  24: e["icon--size-24"],
  28: e["icon--size-28"],
  32: e["icon--size-32"],
  40: e["icon--size-40"],
  52: e["icon--size-52"],
  64: e["icon--size-64"],
  104: e["icon--size-104"]
};
function h({
  className: r = "",
  glyph: o = null,
  size: l
}) {
  var s;
  const a = (s = x()) == null ? void 0 : s.size, i = l ?? a ?? "24", z = I[i], u = [e.icon, z, r].filter(Boolean).join(" "), t = C[i], d = o == null ? /* @__PURE__ */ n(S, { size: t, "aria-hidden": !0 }) : c.isValidElement(o) ? c.cloneElement(
    o,
    {
      size: t
    }
  ) : o;
  return /* @__PURE__ */ n("div", { className: u, "aria-hidden": !0, children: /* @__PURE__ */ n("div", { className: e["icon__glyph-area"], children: d }) });
}
export {
  _ as IconSlotContext,
  C as SVG_SIZE_MAP,
  h as default,
  x as useIconSlotContext
};
//# sourceMappingURL=Icon.js.map
