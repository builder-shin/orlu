import { jsx as i } from "react/jsx-runtime";
import { toKebab as d } from "../../utils/string.js";
import a from "./UnreadBadge.module.scss.js";
function b({
  "aria-label": e = "unread",
  className: o = "",
  context: t = "team-icon",
  size: s = "8"
}) {
  const r = a[`unread-badge--size-${s}`], n = a[`unread-badge--context-${d(t)}`], l = [a["unread-badge"], r, n, o].filter(Boolean).join(" ");
  return /* @__PURE__ */ i("span", { className: l, role: "status", "aria-label": e });
}
export {
  b as default
};
//# sourceMappingURL=UnreadBadge.js.map
