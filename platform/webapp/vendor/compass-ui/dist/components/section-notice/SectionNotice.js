import { jsxs as l, jsx as e } from "react/jsx-runtime";
import h from "../button/Button.js";
import A from "../icon-button/IconButton.js";
import n, { IconSlotContext as j } from "../icon/Icon.js";
import __f from "@orlu/compass-icons/components/information-outline.js";const f=__f&&__f.default?__f.default:__f;
import __S from "@orlu/compass-icons/components/alert-outline.js";const S=__S&&__S.default?__S.default:__S;
import __w from "@orlu/compass-icons/components/alert-circle-outline.js";const w=__w&&__w.default?__w.default:__w;
import __D from "@orlu/compass-icons/components/check-circle-outline.js";const D=__D&&__D.default?__D.default:__D;
import __E from "@orlu/compass-icons/components/close.js";const E=__E&&__E.default?__E.default:__E;
import { mergeClassNames as F } from "../../utils/props.js";
import i from "./SectionNotice.module.scss.js";
const T = {
  info: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(f, {}) }),
  warning: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(w, {}) }),
  danger: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(S, {}) }),
  success: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(D, {}) }),
  hint: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(f, {}) })
};
function V({
  className: p = "",
  type: t = "info",
  icon: r,
  title: _,
  description: a,
  primaryButtonLabel: c,
  onPrimaryAction: C,
  secondaryButtonLabel: s,
  onSecondaryAction: N,
  primaryActionDisabled: g,
  primaryActionLoading: I,
  secondaryActionDisabled: u,
  secondaryActionLoading: z,
  onDismiss: m,
  dismissLabel: v = "Dismiss",
  dismissButtonProps: o,
  ...y
}) {
  const O = i[`section-notice--type-${t.toLowerCase()}`], k = [i["section-notice"], O, p].filter(Boolean).join(" "), d = r !== void 0 ? r : T[t], x = c != null || s != null;
  return /* @__PURE__ */ l("div", { ...y, className: k, children: [
    /* @__PURE__ */ l("div", { className: i["section-notice__content"], children: [
      d != null && /* @__PURE__ */ e("span", { className: i["section-notice__icon"], "aria-hidden": !0, children: /* @__PURE__ */ e(j.Provider, { value: { size: "20" }, children: d }) }),
      /* @__PURE__ */ l("div", { className: i["section-notice__body"], children: [
        /* @__PURE__ */ e("p", { className: i["section-notice__title"], children: _ }),
        a != null && /* @__PURE__ */ e("div", { className: i["section-notice__description"], children: a }),
        x && /* @__PURE__ */ l("div", { className: i["section-notice__actions"], children: [
          c != null && /* @__PURE__ */ e(
            h,
            {
              emphasis: "primary",
              size: "small",
              disabled: g,
              loading: I,
              onClick: C,
              children: c
            }
          ),
          s != null && /* @__PURE__ */ e(
            h,
            {
              emphasis: "secondary",
              size: "small",
              disabled: u,
              loading: z,
              onClick: N,
              children: s
            }
          )
        ] })
      ] })
    ] }),
    m != null && /* @__PURE__ */ e(
      A,
      {
        ...o,
        className: F(
          i["section-notice__dismiss"],
          o == null ? void 0 : o.className
        ),
        "aria-label": v,
        size: "small",
        icon: /* @__PURE__ */ e(n, { size: "16", glyph: /* @__PURE__ */ e(E, {}) }),
        onClick: m
      }
    )
  ] });
}
export {
  V as default
};
//# sourceMappingURL=SectionNotice.js.map
