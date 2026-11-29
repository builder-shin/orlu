import { jsxs as _, jsx as u } from "react/jsx-runtime";
import { useRef as c, useState as h, useEffect as j } from "react";
import e from "./ReactionButton.module.scss.js";
const R = (n, t) => `${n} ${t} reaction${t !== 1 ? "s" : ""}`;
function C({
  emoji: n,
  count: t,
  byCurrentUser: a = !1,
  formatLabel: l = R,
  className: m = "",
  onClick: f,
  ...d
}) {
  const o = c(t), r = c(void 0), [i, s] = h(null);
  j(() => (t !== o.current && (clearTimeout(r.current), s(t > o.current ? "up" : "down"), o.current = t, r.current = setTimeout(() => s(null), 300)), () => clearTimeout(r.current)), [t]);
  const p = [
    e["reaction-button"],
    a ? e["reaction-button--mine"] : "",
    m
  ].filter(Boolean).join(" "), b = [
    e["reaction-button__count"],
    i === "up" ? e["reaction-button__count--anim-up"] : "",
    i === "down" ? e["reaction-button__count--anim-down"] : ""
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ _(
    "button",
    {
      type: "button",
      className: p,
      onClick: f,
      "aria-label": l(n, t),
      "aria-pressed": a,
      ...d,
      children: [
        /* @__PURE__ */ u("span", { className: e["reaction-button__emoji"], "aria-hidden": !0, children: n }),
        /* @__PURE__ */ u("span", { className: b, children: t })
      ]
    }
  );
}
export {
  C as default
};
//# sourceMappingURL=ReactionButton.js.map
