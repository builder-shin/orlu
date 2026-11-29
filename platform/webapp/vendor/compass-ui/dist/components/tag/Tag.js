import { jsxs as g, jsx as s } from "react/jsx-runtime";
import { IconSlotContext as m } from "../icon/Icon.js";
import a from "./Tag.module.scss.js";
const p = {
  "x-small": "10",
  small: "12"
}, d = {
  default: a["tag--type-default"],
  info: a["tag--type-info"],
  "info-dim": a["tag--type-info-dim"],
  danger: a["tag--type-danger"],
  success: a["tag--type-success"],
  warning: a["tag--type-warning"]
};
function y({
  label: l,
  type: n = "default",
  size: t = "x-small",
  casing: i = "title-case",
  leadingIcon: e,
  className: o = "",
  ...r
}) {
  const c = [
    a.tag,
    d[n],
    t === "small" ? a["tag--size-small"] : a["tag--size-x-small"],
    i === "all-caps" ? a["tag--casing-all-caps"] : "",
    o
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ g("span", { ...r, className: c, children: [
    e && /* @__PURE__ */ s("span", { className: a.tag__icon, "aria-hidden": !0, children: /* @__PURE__ */ s(m.Provider, { value: { size: p[t] }, children: e }) }),
    /* @__PURE__ */ s("span", { className: a.tag__label, children: l })
  ] });
}
export {
  y as default
};
//# sourceMappingURL=Tag.js.map
