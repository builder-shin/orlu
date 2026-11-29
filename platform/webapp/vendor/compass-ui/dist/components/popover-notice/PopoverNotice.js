import { jsxs as p, jsx as o } from "react/jsx-runtime";
import __u from "@orlu/compass-icons/components/close.js";const u=__u&&__u.default?__u.default:__u;
import __z from "@orlu/compass-icons/components/information-outline.js";const z=__z&&__z.default?__z.default:__z;
import __y from "@orlu/compass-icons/components/check-circle-outline.js";const y=__y&&__y.default?__y.default:__y;
import __A from "@orlu/compass-icons/components/alert-circle-outline.js";const A=__A&&__A.default?__A.default:__A;
import __b from "@orlu/compass-icons/components/alert-outline.js";const b=__b&&__b.default?__b.default:__b;
import O from "../button/Button.js";
import k from "../checkbox/Checkbox.js";
import w from "../icon-button/IconButton.js";
import n, { IconSlotContext as x } from "../icon/Icon.js";
import { mergeClassNames as j } from "../../utils/props.js";
import e from "./PopoverNotice.module.scss.js";
const S = {
  info: /* @__PURE__ */ o(n, { size: "20", glyph: /* @__PURE__ */ o(z, {}) }),
  success: /* @__PURE__ */ o(n, { size: "20", glyph: /* @__PURE__ */ o(y, {}) }),
  warning: /* @__PURE__ */ o(n, { size: "20", glyph: /* @__PURE__ */ o(A, {}) }),
  danger: /* @__PURE__ */ o(n, { size: "20", glyph: /* @__PURE__ */ o(b, {}) })
}, R = {
  info: e["popover-notice__icon--info"],
  success: e["popover-notice__icon--success"],
  warning: e["popover-notice__icon--warning"],
  danger: e["popover-notice__icon--danger"]
};
function Q({
  title: m,
  children: d,
  variant: r,
  icon: t,
  actions: c,
  showCheckbox: _ = !1,
  checkboxLabel: h = "Don't show this confirmation again",
  onClose: a,
  closeLabel: f = "Close",
  closeButtonProps: l,
  className: v = "",
  ...g
}) {
  const s = t ?? (r ? S[r] : null), C = !t && r ? R[r] : "", N = [
    e["popover-notice"],
    s == null ? e["popover-notice--no-icon"] : "",
    v
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ p("div", { ...g, className: N, children: [
    /* @__PURE__ */ p("div", { className: e["popover-notice__content"], children: [
      s != null && /* @__PURE__ */ o(
        "div",
        {
          className: [e["popover-notice__icon"], C].filter(Boolean).join(" "),
          "aria-hidden": !0,
          children: /* @__PURE__ */ o(x.Provider, { value: { size: "20" }, children: s })
        }
      ),
      /* @__PURE__ */ p("div", { className: e["popover-notice__body"], children: [
        /* @__PURE__ */ o("div", { className: e["popover-notice__title-row"], children: /* @__PURE__ */ o("span", { className: e["popover-notice__title"], children: m }) }),
        /* @__PURE__ */ o("div", { className: e["popover-notice__description"], children: d }),
        c && c.length > 0 && /* @__PURE__ */ o("div", { className: e["popover-notice__actions"], children: c.map((i, I) => /* @__PURE__ */ o(
          O,
          {
            emphasis: i.emphasis ?? "primary",
            size: "small",
            disabled: i.disabled,
            loading: i.loading,
            onClick: i.onClick,
            children: i.label
          },
          I
        )) }),
        _ && /* @__PURE__ */ o(k, { size: "medium", children: h })
      ] })
    ] }),
    a && /* @__PURE__ */ o(
      w,
      {
        ...l,
        className: j(
          e["popover-notice__close"],
          l == null ? void 0 : l.className
        ),
        "aria-label": f,
        size: "small",
        icon: /* @__PURE__ */ o(n, { size: "16", glyph: /* @__PURE__ */ o(u, {}) }),
        onClick: a
      }
    )
  ] });
}
export {
  Q as default
};
//# sourceMappingURL=PopoverNotice.js.map
