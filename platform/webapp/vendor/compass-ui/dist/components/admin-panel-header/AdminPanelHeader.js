import { jsx as e, jsxs as a } from "react/jsx-runtime";
import __L from "@orlu/compass-icons/components/chevron-down.js";const L=__L&&__L.default?__L.default:__L;
import __M from "@orlu/compass-icons/components/chevron-up.js";const M=__M&&__M.default?__M.default:__M;
import __T from "@orlu/compass-icons/components/cog-outline.js";const T=__T&&__T.default?__T.default:__T;
import __U from "@orlu/compass-icons/components/mattermost.js";const U=__U&&__U.default?__U.default:__U;
import q from "../button/Button.js";
import r, { IconSlotContext as E } from "../icon/Icon.js";
import F from "../icon-button/IconButton.js";
import p from "../tag/Tag.js";
import G from "../switch/Switch.js";
import l from "./AdminPanelHeader.module.scss.js";
function w({
  titleId: u,
  title: f,
  subtitle: d,
  headerActions: t,
  iconLeft: h = !1,
  leadingIcon: _,
  showBeta: v = !1,
  betaLabel: y = "Beta",
  showEnterpriseLabel: z = !1,
  enterpriseLabel: N = "Enterprise",
  showButton: m = !1,
  buttonLabel: I = "Button",
  onButtonClick: g,
  showSwitch: s = !1,
  switchLabel: k = "Off",
  switchChecked: b,
  defaultSwitchChecked: x,
  onSwitchChange: i,
  switchDisabled: C,
  expandable: o = !1,
  isExpanded: n = !1,
  onToggleExpand: B,
  expandLabel: j = "Expand section",
  collapseLabel: O = "Collapse section",
  showDivider: P = !0,
  className: A = ""
}) {
  const D = s || m || t != null || o, H = /* @__PURE__ */ e(r, { size: "20", glyph: /* @__PURE__ */ e(T, {}) });
  return /* @__PURE__ */ e(
    "header",
    {
      className: [
        l["admin-panel-header"],
        P ? l["admin-panel-header--divided"] : "",
        A
      ].filter(Boolean).join(" ").trim(),
      children: /* @__PURE__ */ a("div", { className: l["admin-panel-header__main"], children: [
        /* @__PURE__ */ a("div", { className: l["admin-panel-header__start"], children: [
          h ? /* @__PURE__ */ e("div", { className: l["admin-panel-header__leading"], "aria-hidden": !0, children: /* @__PURE__ */ e(E.Provider, { value: { size: "20" }, children: _ ?? H }) }) : null,
          /* @__PURE__ */ a("div", { className: l["admin-panel-header__title-stack"], children: [
            /* @__PURE__ */ a("div", { className: l["admin-panel-header__title-row"], children: [
              /* @__PURE__ */ e("h2", { id: u, className: l["admin-panel-header__title"], children: f }),
              z ? /* @__PURE__ */ e(
                p,
                {
                  label: N,
                  size: "x-small",
                  type: "default",
                  leadingIcon: /* @__PURE__ */ e(r, { size: "10", glyph: /* @__PURE__ */ e(U, {}) })
                }
              ) : null,
              v ? /* @__PURE__ */ e(p, { label: y, size: "x-small", type: "default" }) : null
            ] }),
            d != null ? /* @__PURE__ */ e("p", { className: l["admin-panel-header__subtitle"], children: d }) : null
          ] })
        ] }),
        D ? /* @__PURE__ */ a("div", { className: l["admin-panel-header__actions"], children: [
          s ? /* @__PURE__ */ e(
            G,
            {
              size: "medium",
              checked: b,
              defaultChecked: x,
              disabled: C,
              onChange: (c) => {
                i == null || i(c.target.checked, c);
              },
              children: k
            }
          ) : null,
          m ? /* @__PURE__ */ e(
            q,
            {
              type: "button",
              size: "medium",
              emphasis: "primary",
              onClick: g,
              children: I
            }
          ) : null,
          t,
          o ? /* @__PURE__ */ e(
            F,
            {
              type: "button",
              style: "default",
              size: "medium",
              "aria-label": n ? O : j,
              "aria-expanded": n,
              onClick: B,
              icon: /* @__PURE__ */ e(
                r,
                {
                  size: "20",
                  glyph: n ? /* @__PURE__ */ e(M, {}) : /* @__PURE__ */ e(L, {})
                }
              )
            }
          ) : null
        ] }) : null
      ] })
    }
  );
}
export {
  w as default
};
//# sourceMappingURL=AdminPanelHeader.js.map
