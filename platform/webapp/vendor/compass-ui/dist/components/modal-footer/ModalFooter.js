import { jsx as l, jsxs as c } from "react/jsx-runtime";
import o from "./ModalFooter.module.scss.js";
function v({
  className: d = "",
  type: e = "2-actions",
  divider: i = !0,
  leading: r,
  children: s
}) {
  const a = e === "spacer-small" || e === "spacer-large", t = i && !a, n = o[`modal-footer--type-${e}`];
  return /* @__PURE__ */ l(
    "div",
    {
      className: [
        o["modal-footer"],
        n,
        t && o["modal-footer--divider"],
        !t && !a && o["modal-footer--no-divider"],
        d
      ].filter(Boolean).join(" "),
      children: !a && /* @__PURE__ */ c("div", { className: o["modal-footer__content"], children: [
        r != null && /* @__PURE__ */ l("div", { className: o["modal-footer__leading"], children: r }),
        s != null && /* @__PURE__ */ l("div", { className: o["modal-footer__actions"], children: s })
      ] })
    }
  );
}
export {
  v as default
};
//# sourceMappingURL=ModalFooter.js.map
