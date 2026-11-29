import { jsx as e } from "react/jsx-runtime";
import n from "./MenuGroupHeading.module.scss.js";
function s({
  label: r,
  className: a = "",
  ...o
}) {
  return /* @__PURE__ */ e(
    "div",
    {
      className: [n["menu-group-heading"], a].filter(Boolean).join(" "),
      ...o,
      children: /* @__PURE__ */ e("span", { className: n["menu-group-heading__label"], children: r })
    }
  );
}
export {
  s as default
};
//# sourceMappingURL=MenuGroupHeading.js.map
