import { jsxs as x, jsx as o } from "react/jsx-runtime";
import C from "../status-badge/StatusBadge.js";
import { toKebab as m } from "../../utils/string.js";
import e from "./UserAvatar.module.scss.js";
const c = [
  "red",
  "purple",
  "neutral",
  "blue",
  "cyan",
  "yellow",
  "green",
  "orange"
], v = {
  12: "xx-small",
  16: "xx-small",
  20: "x-small",
  24: "x-small",
  28: "x-small",
  32: "small",
  40: "small",
  48: "small",
  56: "medium",
  64: "medium",
  72: "medium",
  80: "medium",
  96: "large",
  120: "large"
};
function A(l) {
  let s = 0;
  for (let a = 0; a < l.length; a++)
    s = s * 31 + l.charCodeAt(a) | 0;
  return c[Math.abs(s) % c.length];
}
function N(l) {
  var r;
  const s = l.trim();
  if (!s) return "";
  const a = s.split(/\s+/)[0];
  return a[0].toUpperCase() + (((r = a[1]) == null ? void 0 : r.toLowerCase()) ?? "");
}
function L({
  alt: l,
  className: s = "",
  src: a,
  name: r,
  fallbackColor: u,
  size: t = "48",
  status: f = !1,
  ...d
}) {
  const h = e[`user-avatar--size-${m(t)}`], p = [e["user-avatar"], h, s].filter(Boolean).join(" "), n = !a, i = r ?? l, _ = n ? N(i) : "", b = u ?? A(i), g = n ? e[`user-avatar__fallback--${m(b)}`] : "";
  return /* @__PURE__ */ x("div", { className: p, "data-size": t, children: [
    n ? /* @__PURE__ */ o(
      "span",
      {
        className: [e["user-avatar__fallback"], g].filter(Boolean).join(" "),
        role: "img",
        "aria-label": l,
        children: _
      }
    ) : /* @__PURE__ */ o(
      "img",
      {
        ...d,
        alt: l,
        className: e["user-avatar__image"],
        src: a,
        width: Number(t),
        height: Number(t)
      }
    ),
    f && /* @__PURE__ */ o("span", { className: e["user-avatar__status"], children: /* @__PURE__ */ o(C, { status: "online", size: v[t] }) })
  ] });
}
export {
  L as default
};
//# sourceMappingURL=UserAvatar.js.map
