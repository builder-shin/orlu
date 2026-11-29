import { jsx as r } from "react/jsx-runtime";
import e from "./Emoji.module.scss.js";
const t = {
  10: e["emoji--size-10"],
  12: e["emoji--size-12"],
  16: e["emoji--size-16"],
  20: e["emoji--size-20"],
  24: e["emoji--size-24"],
  28: e["emoji--size-28"],
  32: e["emoji--size-32"],
  40: e["emoji--size-40"],
  52: e["emoji--size-52"],
  64: e["emoji--size-64"],
  104: e["emoji--size-104"]
};
function a({
  className: i = "",
  emoji: o,
  size: s = "24"
}) {
  const m = t[s], j = [e.emoji, m, i].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("span", { className: j, role: "img", "aria-hidden": !0, children: o });
}
export {
  a as default
};
//# sourceMappingURL=Emoji.js.map
