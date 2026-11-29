import { jsx as e, jsxs as o, Fragment as l } from "react/jsx-runtime";
import ___ from "@orlu/compass-icons/components/alert-circle-outline.js";const _=___&&___.default?___.default:___;
import __N from "@orlu/compass-icons/components/alert-outline.js";const N=__N&&__N.default?__N.default:__N;
import s from "../button/Button.js";
import n from "./AdminPanelFooter.module.scss.js";
const y = "There are outstanding issues in the form above.", v = "There are errors in the form above.";
function F({
  saveLabel: c = "Save",
  cancelLabel: m = "Cancel",
  onSave: d,
  onCancel: p,
  saveDisabled: f = !0,
  status: r = "none",
  statusMessage: t,
  className: u = ""
}) {
  let i = null;
  if (r === "warning") {
    const a = t ?? y;
    i = /* @__PURE__ */ o(l, { children: [
      /* @__PURE__ */ e("span", { className: n["admin-panel-footer__status-icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(N, { size: 12 }) }),
      /* @__PURE__ */ e("span", { children: a })
    ] });
  }
  if (r === "error") {
    const a = t ?? v;
    i = /* @__PURE__ */ o(l, { children: [
      /* @__PURE__ */ e("span", { className: n["admin-panel-footer__status-icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(_, { size: 12 }) }),
      /* @__PURE__ */ e("span", { children: a })
    ] });
  }
  const h = r === "warning" ? n["admin-panel-footer--status-warning"] : r === "error" ? n["admin-panel-footer--status-error"] : "";
  return /* @__PURE__ */ e(
    "footer",
    {
      className: [n["admin-panel-footer"], h, u].filter(Boolean).join(" ").trim(),
      role: "contentinfo",
      children: /* @__PURE__ */ o("div", { className: n["admin-panel-footer__inner"], children: [
        /* @__PURE__ */ o("div", { className: n["admin-panel-footer__actions"], children: [
          /* @__PURE__ */ e(
            s,
            {
              type: "button",
              size: "medium",
              emphasis: "primary",
              disabled: f,
              onClick: d,
              children: c
            }
          ),
          /* @__PURE__ */ e(
            s,
            {
              type: "button",
              size: "medium",
              emphasis: "tertiary",
              onClick: p,
              children: m
            }
          )
        ] }),
        i != null ? /* @__PURE__ */ e("div", { className: n["admin-panel-footer__status"], role: "alert", children: i }) : null
      ] })
    }
  );
}
export {
  F as default
};
//# sourceMappingURL=AdminPanelFooter.js.map
