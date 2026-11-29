import { jsx as d } from "react/jsx-runtime";
import { toKebab as a } from "../../utils/string.js";
import t from "./MentionBadge.module.scss.js";
const b = (e) => `${e} mention${e === 1 ? "" : "s"}`;
function $({
  className: e = "",
  count: n,
  location: i = "sidebar",
  size: s = "small",
  formatLabel: r = b
}) {
  const o = n > 99 ? "99+" : String(n), l = o.length, m = [
    t["mention-badge"],
    t[`mention-badge--size-${a(s)}`],
    t[`mention-badge--digits-${l}`],
    i !== "sidebar" ? t[`mention-badge--location-${a(i)}`] : "",
    e
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ d("span", { className: m, "aria-label": r(n), children: o });
}
export {
  $ as default
};
//# sourceMappingURL=MentionBadge.js.map
