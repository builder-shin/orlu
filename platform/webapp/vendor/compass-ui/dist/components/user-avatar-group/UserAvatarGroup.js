import { jsxs as l, jsx as e } from "react/jsx-runtime";
import m from "../tooltip/Tooltip.js";
import v from "../user-avatar/UserAvatar.js";
import a from "./UserAvatarGroup.module.scss.js";
const b = (r) => `${r} participants`, N = (r) => `${r} more participants`;
function h(r) {
  return r.length === 0 ? "" : r.length === 1 ? r[0].name : r.length <= 3 ? r.map((o) => o.name).join(", ") : `${r.slice(0, 2).map((o) => o.name).join(", ")}, +${r.length - 2} more`;
}
function d({
  avatars: r,
  className: o = "",
  max: i = 3,
  size: s = "20",
  formatGroupLabel: u = b,
  formatOverflowLabel: c = N,
  formatOverflowNames: g = h
}) {
  const _ = r.slice(0, i), p = r.slice(i), n = p.length, f = [
    a["user-avatar-group"],
    s !== "20" ? a[`user-avatar-group--size-${s}`] : "",
    o
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ l(
    "div",
    {
      className: f,
      role: "group",
      "aria-label": u(r.length),
      children: [
        _.map((t) => /* @__PURE__ */ l("span", { className: a["user-avatar-group__item"], children: [
          /* @__PURE__ */ e("span", { className: a["user-avatar-group__trigger"], children: /* @__PURE__ */ e(
            v,
            {
              src: t.src,
              alt: t.name,
              name: t.name,
              size: s
            }
          ) }),
          /* @__PURE__ */ e(
            "div",
            {
              className: a["user-avatar-group__tooltip-layer"],
              role: "presentation",
              children: /* @__PURE__ */ e(
                m,
                {
                  arrow: "bottom",
                  className: a["user-avatar-group__tooltip"],
                  label: t.name
                }
              )
            }
          )
        ] }, t.key)),
        n > 0 && /* @__PURE__ */ l(
          "span",
          {
            className: [
              a["user-avatar-group__item"],
              a["user-avatar-group__overflow"]
            ].join(" "),
            "aria-label": c(n),
            children: [
              /* @__PURE__ */ l("span", { className: a["user-avatar-group__trigger"], children: [
                "+",
                n
              ] }),
              /* @__PURE__ */ e(
                "div",
                {
                  className: a["user-avatar-group__tooltip-layer"],
                  role: "presentation",
                  children: /* @__PURE__ */ e(
                    m,
                    {
                      arrow: "bottom",
                      className: a["user-avatar-group__tooltip"],
                      label: g(p)
                    }
                  )
                }
              )
            ]
          }
        )
      ]
    }
  );
}
export {
  d as default
};
//# sourceMappingURL=UserAvatarGroup.js.map
