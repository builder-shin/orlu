import { jsxs as i, jsx as r } from "react/jsx-runtime";
import l from "../icon/Icon.js";
import __n from "@orlu/compass-icons/components/alert-circle-outline.js";const n=__n&&__n.default?__n.default:__n;
import e from "./ErrorMessage.module.scss.js";
function f({
  className: s = "",
  message: o,
  ...a
}) {
  const t = [e["error-message"], s].filter(Boolean).join(" ");
  return /* @__PURE__ */ i("div", { ...a, className: t, role: "alert", children: [
    /* @__PURE__ */ r("span", { className: e["error-message__icon"], "aria-hidden": !0, children: /* @__PURE__ */ r(l, { size: "12", glyph: /* @__PURE__ */ r(n, {}) }) }),
    /* @__PURE__ */ r("span", { className: e["error-message__text"], children: o })
  ] });
}
export {
  f as default
};
//# sourceMappingURL=ErrorMessage.js.map
