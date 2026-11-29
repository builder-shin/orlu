import { jsx as e } from "react/jsx-runtime";
import n from "./Illustration.module.scss.js";
function f({
  children: l,
  className: s = "",
  width: i,
  height: a,
  "aria-label": o
}) {
  const r = [n.illustration, s].filter(Boolean).join(" "), t = o !== void 0 && o !== "";
  return /* @__PURE__ */ e(
    "span",
    {
      className: r,
      style: { width: i, height: a },
      role: t ? "img" : void 0,
      "aria-label": t ? o : void 0,
      "aria-hidden": !t,
      children: l
    }
  );
}
export {
  f as default
};
//# sourceMappingURL=Illustration.js.map
