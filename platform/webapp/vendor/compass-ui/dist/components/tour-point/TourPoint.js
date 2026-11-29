import { jsxs as i, jsx as o } from "react/jsx-runtime";
import __v from "@orlu/compass-icons/components/close.js";const v=__v&&__v.default?__v.default:__v;
import __C from "@orlu/compass-icons/components/chevron-right.js";const C=__C&&__C.default?__C.default:__C;
import I from "../button/Button.js";
import m from "../icon/Icon.js";
import j from "../icon-button/IconButton.js";
import x from "../pagination-dots/PaginationDots.js";
import { mergeClassNames as y } from "../../utils/props.js";
import { toKebab as z } from "../../utils/string.js";
import e from "./TourPoint.module.scss.js";
function T({
  title: c,
  children: d,
  media: l,
  pointerPosition: r = "top-center",
  showPulsingDot: u = !0,
  onClose: s,
  closeLabel: _ = "Close",
  closeButtonProps: t,
  progress: a,
  primaryAction: n,
  className: h = "",
  ...N
}) {
  const p = r !== "none", f = p && e[`tour-point--pointer-${z(r)}`], g = [e["tour-point"], f, h].filter(Boolean).join(" "), b = a != null || n != null;
  return /* @__PURE__ */ i("div", { ...N, className: g, children: [
    p && /* @__PURE__ */ i("span", { className: e["tour-point__pointer"], "aria-hidden": !0, children: [
      /* @__PURE__ */ o("span", { className: e["tour-point__pointer-triangle"] }),
      u && /* @__PURE__ */ i("span", { className: e["tour-point__pointer-pulse"], children: [
        /* @__PURE__ */ o("span", { className: e["tour-point__pointer-pulse-ring"] }),
        /* @__PURE__ */ o(
          "span",
          {
            className: [
              e["tour-point__pointer-pulse-ring"],
              e["tour-point__pointer-pulse-ring--delay"]
            ].join(" ")
          }
        ),
        /* @__PURE__ */ o("span", { className: e["tour-point__pointer-pulse-core"] })
      ] })
    ] }),
    /* @__PURE__ */ i("div", { className: e["tour-point__panel"], children: [
      /* @__PURE__ */ i("div", { className: e["tour-point__header"], children: [
        /* @__PURE__ */ o("h2", { className: e["tour-point__title"], children: c }),
        s && /* @__PURE__ */ o(
          j,
          {
            ...t,
            className: y(
              e["tour-point__close"],
              t == null ? void 0 : t.className
            ),
            "aria-label": _,
            size: "small",
            padding: "compact",
            style: "default",
            icon: /* @__PURE__ */ o(m, { size: "16", glyph: /* @__PURE__ */ o(v, {}) }),
            onClick: s
          }
        )
      ] }),
      /* @__PURE__ */ i("div", { className: e["tour-point__body"], children: [
        /* @__PURE__ */ o("div", { className: e["tour-point__description"], children: d }),
        l != null && /* @__PURE__ */ o("div", { className: e["tour-point__media"], children: l })
      ] }),
      b && /* @__PURE__ */ i("div", { className: e["tour-point__footer"], children: [
        a != null ? /* @__PURE__ */ o(
          x,
          {
            className: e["tour-point__progress"],
            pages: a.pages,
            activePage: a.activePage,
            dotStyle: "on-primary",
            onPageChange: a.onPageChange,
            label: a.label,
            formatPageLabel: a.formatPageLabel
          }
        ) : /* @__PURE__ */ o(
          "span",
          {
            className: e["tour-point__footer-spacer"],
            "aria-hidden": !0
          }
        ),
        n != null ? /* @__PURE__ */ o("div", { className: e["tour-point__next-wrap"], children: /* @__PURE__ */ o(
          I,
          {
            emphasis: "primary",
            size: "small",
            trailingIcon: /* @__PURE__ */ o(m, { size: "16", glyph: /* @__PURE__ */ o(C, {}) }),
            disabled: n.disabled,
            loading: n.loading,
            onClick: n.onClick,
            children: n.label
          }
        ) }) : null
      ] })
    ] })
  ] });
}
export {
  T as default
};
//# sourceMappingURL=TourPoint.js.map
