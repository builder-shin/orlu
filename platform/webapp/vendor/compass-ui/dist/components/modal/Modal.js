import { jsx as n, jsxs as A } from "react/jsx-runtime";
import { useRef as c, useEffect as D, useId as G } from "react";
import { useModalFocus as J } from "../../hooks/use-modal-focus.js";
import { usePopoverTransition as O } from "../../hooks/use-popover-transition.js";
import Q from "../scrollbar/Scrollbar.js";
import U from "../modal-footer/ModalFooter.js";
import V from "../modal-header/ModalHeader.js";
import { toKebab as W } from "../../utils/string.js";
import o from "./Modal.module.scss.js";
function X({
  className: t = "",
  style: a,
  size: d = "small",
  title: e,
  subtitle: r,
  subtitlePlacement: m = "below",
  hideTitle: s = !1,
  showBackButton: l = !1,
  onBack: i,
  backLabel: I,
  backButtonProps: j,
  onClose: f,
  closeLabel: w,
  closeButtonProps: F,
  headerDivider: N = !0,
  headerAction: x,
  headerSlot: z,
  bodyPadding: b = "default",
  scrollable: B = !0,
  children: g,
  footer: p,
  footerLeading: v,
  footerType: u = "2-actions",
  footerDivider: C = !0,
  closeOnEscape: H = !0,
  initialFocusRef: K,
  active: P,
  transition: _,
  visible: R,
  ...S
}) {
  const y = c(null);
  J(y, {
    initialFocusRef: K,
    closeOnEscape: H,
    onClose: f,
    active: P
  });
  const M = G(), $ = o[`modal--size-${W(d)}`], k = [
    o["modal__body-inner"],
    b === "menu" && o["modal__body-inner--menu"],
    b === "none" && o["modal__body-inner--none"]
  ].filter(Boolean).join(" "), h = /* @__PURE__ */ n("div", { className: k, children: g }), q = p != null || v != null || u === "spacer-small" || u === "spacer-large";
  return /* @__PURE__ */ A(
    "div",
    {
      ...S,
      ref: y,
      tabIndex: -1,
      className: [
        o.modal,
        $,
        _ && o["modal--transition"],
        _ && R && o["modal--visible"],
        t
      ].filter(Boolean).join(" "),
      style: a,
      role: "dialog",
      "aria-modal": "true",
      "aria-labelledby": M,
      children: [
        /* @__PURE__ */ n(
          V,
          {
            title: e,
            titleId: M,
            subtitle: r,
            subtitlePlacement: m,
            hideTitle: s,
            showBackButton: l,
            onBack: i,
            backLabel: I,
            backButtonProps: j,
            onClose: f,
            closeLabel: w,
            closeButtonProps: F,
            divider: N,
            headerAction: x,
            headerSlot: z
          }
        ),
        /* @__PURE__ */ n("div", { className: o.modal__body, children: B ? /* @__PURE__ */ n(Q, { children: h }) : h }),
        q && /* @__PURE__ */ n(
          U,
          {
            type: u,
            divider: C,
            leading: v,
            children: p
          }
        )
      ]
    }
  );
}
function no({ open: t, onExited: a, ...d }) {
  const e = t !== void 0, { mounted: r, visible: m } = O(t ?? !0), s = c(r), l = c(a);
  return l.current = a, D(() => {
    var i;
    s.current && !r && e && ((i = l.current) == null || i.call(l)), s.current = r;
  }, [r, e]), e && !r ? null : /* @__PURE__ */ n(
    X,
    {
      ...d,
      active: t ?? !0,
      transition: e,
      visible: m
    }
  );
}
export {
  no as default
};
//# sourceMappingURL=Modal.js.map
