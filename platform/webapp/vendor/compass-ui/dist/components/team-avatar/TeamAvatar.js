import { jsxs as f, jsx as e } from "react/jsx-runtime";
import u from "../mention-badge/MentionBadge.js";
import a from "./TeamAvatar.module.scss.js";
function h({
  alt: s = "",
  badge: t,
  className: n = "",
  initials: m = "Ac",
  size: r = "40",
  src: i,
  state: c = "default"
}) {
  const l = parseInt(r, 10), o = c === "active", v = t != null && t > 0 && l <= 64 && !o, d = [
    a["team-avatar"],
    a[`team-avatar--size-${r}`],
    o && a["team-avatar--active"],
    n
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ f("div", { className: d, children: [
    /* @__PURE__ */ e("div", { className: a["team-avatar__inner"], children: i ? /* @__PURE__ */ e("img", { src: i, alt: s, className: a["team-avatar__image"] }) : /* @__PURE__ */ e(
      "div",
      {
        className: a["team-avatar__fallback"],
        "aria-label": s || m,
        children: m
      }
    ) }),
    v && /* @__PURE__ */ e(
      u,
      {
        count: t,
        size: "medium",
        className: a["team-avatar__badge"]
      }
    )
  ] });
}
export {
  h as default
};
//# sourceMappingURL=TeamAvatar.js.map
