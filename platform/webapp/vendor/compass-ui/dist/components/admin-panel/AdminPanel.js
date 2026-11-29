import { jsxs as G, jsx as l } from "react/jsx-runtime";
import { useId as J, useState as K } from "react";
import L from "../admin-panel-header/AdminPanelHeader.js";
import s from "./AdminPanel.module.scss.js";
function W({
  title: c,
  subtitle: m,
  headerActions: p,
  children: n,
  className: f = "",
  iconLeft: _ = !1,
  leadingIcon: v,
  showBeta: u = !1,
  betaLabel: x = "Beta",
  showEnterpriseLabel: E = !1,
  enterpriseLabel: N = "Enterprise",
  showButton: j = !1,
  buttonLabel: y = "Button",
  onButtonClick: B,
  showSwitch: w = !1,
  switchLabel: A = "Off",
  switchChecked: D,
  defaultSwitchChecked: H,
  onSwitchChange: I,
  switchDisabled: h,
  expandable: e = !1,
  expandedState: o,
  defaultExpandedState: O = "collapsed",
  onExpandedStateChange: a,
  expandLabel: P,
  collapseLabel: T,
  ...U
}) {
  const i = J(), [g, k] = K(O), t = e && o !== void 0, d = (e ? t ? o : g : "expanded") === "expanded", q = (r) => {
    e && (t || k(r), a == null || a(r));
  }, z = () => {
    q(d ? "collapsed" : "expanded");
  }, F = !e || d;
  return /* @__PURE__ */ G(
    "section",
    {
      ...U,
      className: [s["admin-panel"], f].join(" ").trim(),
      "aria-labelledby": i,
      children: [
        /* @__PURE__ */ l(
          L,
          {
            titleId: i,
            title: c,
            subtitle: m,
            headerActions: p,
            iconLeft: _,
            leadingIcon: v,
            showBeta: u,
            betaLabel: x,
            showEnterpriseLabel: E,
            enterpriseLabel: N,
            showButton: j,
            buttonLabel: y,
            onButtonClick: B,
            showSwitch: w,
            switchLabel: A,
            switchChecked: D,
            defaultSwitchChecked: H,
            onSwitchChange: I,
            switchDisabled: h,
            expandable: e,
            isExpanded: d,
            onToggleExpand: z,
            expandLabel: P,
            collapseLabel: T,
            showDivider: F
          }
        ),
        e ? /* @__PURE__ */ l(
          "div",
          {
            className: [
              s["admin-panel__collapse"],
              d ? s["admin-panel__collapse--expanded"] : ""
            ].filter(Boolean).join(" "),
            "aria-hidden": !d,
            children: /* @__PURE__ */ l("div", { className: s["admin-panel__collapse-inner"], children: /* @__PURE__ */ l("div", { className: s["admin-panel__body"], children: n }) })
          }
        ) : /* @__PURE__ */ l("div", { className: s["admin-panel__body"], children: n })
      ]
    }
  );
}
export {
  W as default
};
//# sourceMappingURL=AdminPanel.js.map
