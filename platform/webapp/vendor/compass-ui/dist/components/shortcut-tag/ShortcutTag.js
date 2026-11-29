import { jsx as r } from "react/jsx-runtime";
import t from "./ShortcutTag.module.scss.js";
const i = {
  small: t["shortcut-tag__key--size-small"],
  medium: t["shortcut-tag__key--size-medium"],
  large: t["shortcut-tag__key--size-large"]
}, n = {
  default: t["shortcut-tag__key--location-default"],
  tooltips: t["shortcut-tag__key--location-tooltips"]
};
function m({
  label: o,
  size: s = "small",
  location: a = "default",
  className: e = ""
}) {
  const l = [
    t["shortcut-tag__key"],
    i[s],
    n[a],
    e
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("kbd", { className: l, children: o });
}
function f({
  labels: o,
  size: s = "small",
  location: a = "default",
  className: e = ""
}) {
  const l = [t["shortcut-tag-group"], e].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("span", { className: l, children: o.map((u, c) => /* @__PURE__ */ r(
    m,
    {
      label: u,
      size: s,
      location: a
    },
    `${u}-${c}`
  )) });
}
export {
  f as ShortcutTagGroup,
  m as default
};
//# sourceMappingURL=ShortcutTag.js.map
