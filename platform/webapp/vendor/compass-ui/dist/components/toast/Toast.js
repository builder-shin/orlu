import { jsxs as n, jsx as e } from "react/jsx-runtime";
import __s from "@orlu/compass-icons/components/alert-circle-outline.js";const s=__s&&__s.default?__s.default:__s;
import __I from "@orlu/compass-icons/components/alert-outline.js";const I=__I&&__I.default?__I.default:__I;
import __N from "@orlu/compass-icons/components/check.js";const N=__N&&__N.default?__N.default:__N;
import __g from "@orlu/compass-icons/components/close.js";const g=__g&&__g.default?__g.default:__g;
import __v from "@orlu/compass-icons/components/information-outline.js";const v=__v&&__v.default?__v.default:__v;
import x from "../button/Button.js";
import i, { IconSlotContext as y } from "../icon/Icon.js";
import k from "../icon-button/IconButton.js";
import { mergeClassNames as z } from "../../utils/props.js";
import o from "./Toast.module.scss.js";
const O = {
  general: /* @__PURE__ */ e(s, {}),
  info: /* @__PURE__ */ e(v, {}),
  success: /* @__PURE__ */ e(N, {}),
  danger: /* @__PURE__ */ e(I, {}),
  warning: /* @__PURE__ */ e(s, {})
};
function F({
  className: c = "",
  message: m,
  type: l = "general",
  icon: f,
  actionLabel: r,
  onAction: p,
  onDismiss: t,
  dismissLabel: d = "Dismiss",
  dismissButtonProps: a,
  ...C
}) {
  const h = o[`toast--type-${l.toLowerCase()}`], u = t == null ? o["toast--no-dismiss"] : "", _ = [o.toast, h, u, c].filter(Boolean).join(" ");
  return /* @__PURE__ */ n("div", { ...C, className: _, role: "status", "aria-live": "polite", children: [
    /* @__PURE__ */ n("div", { className: o.toast__content, children: [
      /* @__PURE__ */ e("span", { className: o.toast__icon, "aria-hidden": !0, children: /* @__PURE__ */ e(y.Provider, { value: { size: "16" }, children: f ?? /* @__PURE__ */ e(i, { glyph: O[l] }) }) }),
      /* @__PURE__ */ e("span", { className: o.toast__message, children: m }),
      r != null && /* @__PURE__ */ e(
        x,
        {
          appearance: "default",
          emphasis: "tertiary",
          size: "x-small",
          className: o["toast__action-btn--on-dark"],
          onClick: p,
          children: r
        }
      )
    ] }),
    t != null && /* @__PURE__ */ e(
      k,
      {
        ...a,
        "aria-label": d,
        size: "small",
        className: z(
          o.toast__dismiss,
          a == null ? void 0 : a.className
        ),
        icon: /* @__PURE__ */ e(i, { glyph: /* @__PURE__ */ e(g, {}), size: "16" }),
        onClick: t
      }
    )
  ] });
}
export {
  F as default
};
//# sourceMappingURL=Toast.js.map
