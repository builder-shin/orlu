import { jsxs as r, jsx as e } from "react/jsx-runtime";
import __u from "@orlu/compass-icons/components/arrow-back-ios.js";const u=__u&&__u.default?__u.default:__u;
import __v from "@orlu/compass-icons/components/arrow-collapse.js";const v=__v&&__v.default?__v.default:__v;
import __x from "@orlu/compass-icons/components/arrow-expand.js";const x=__x&&__x.default?__x.default:__x;
import __j from "@orlu/compass-icons/components/close.js";const j=__j&&__j.default?__j.default:__j;
import __B from "@orlu/compass-icons/components/dock-window.js";const B=__B&&__B.default?__B.default:__B;
import i from "../icon/Icon.js";
import s from "../icon-button/IconButton.js";
import A from "../tag/Tag.js";
import a from "./RightSidebarHeader.module.scss.js";
function J({
  title: b,
  secondaryTitle: l,
  tag: o,
  tagType: g = "info",
  leadingIcon: c,
  onBack: d,
  backLabel: f = "Back",
  onExpand: n,
  expanded: t = !1,
  expandLabel: N = "Expand",
  collapseLabel: y = "Collapse",
  onPopout: h,
  popoutLabel: z = "Open in new window",
  onClose: m,
  closeLabel: C = "Close",
  actionLabel: p,
  onActionClick: k,
  actionActive: _ = !1,
  className: w = ""
}) {
  const I = [a["right-sidebar-header"], w].filter(Boolean).join(" ");
  return /* @__PURE__ */ r("div", { className: I, children: [
    /* @__PURE__ */ r("div", { className: a["right-sidebar-header__left"], children: [
      /* @__PURE__ */ r("div", { className: a["right-sidebar-header__primary"], children: [
        d && /* @__PURE__ */ e(
          s,
          {
            className: a["right-sidebar-header__back"],
            size: "small",
            "aria-label": f,
            onClick: d,
            icon: /* @__PURE__ */ e(i, { size: "16", glyph: /* @__PURE__ */ e(u, {}) })
          }
        ),
        c && /* @__PURE__ */ e("span", { className: a["right-sidebar-header__leading-icon"], children: c }),
        /* @__PURE__ */ e("span", { className: a["right-sidebar-header__title"], children: b }),
        o && /* @__PURE__ */ e("span", { className: a["right-sidebar-header__tag"], children: /* @__PURE__ */ e(
          A,
          {
            label: o,
            type: g,
            size: "x-small",
            casing: "all-caps"
          }
        ) })
      ] }),
      l && /* @__PURE__ */ e("div", { className: a["right-sidebar-header__secondary"], children: /* @__PURE__ */ e("span", { className: a["right-sidebar-header__secondary-text"], children: l }) })
    ] }),
    /* @__PURE__ */ r("div", { className: a["right-sidebar-header__actions"], children: [
      p && /* @__PURE__ */ e(
        "button",
        {
          type: "button",
          className: [
            a["right-sidebar-header__action"],
            _ ? a["right-sidebar-header__action--active"] : ""
          ].filter(Boolean).join(" "),
          onClick: k,
          "aria-pressed": _ ? !0 : void 0,
          children: p
        }
      ),
      n && /* @__PURE__ */ e(
        s,
        {
          size: "small",
          "aria-label": t ? y : N,
          onClick: n,
          icon: /* @__PURE__ */ e(
            i,
            {
              size: "16",
              glyph: t ? /* @__PURE__ */ e(v, {}) : /* @__PURE__ */ e(x, {})
            }
          )
        }
      ),
      h && /* @__PURE__ */ e(
        s,
        {
          size: "small",
          "aria-label": z,
          onClick: h,
          icon: /* @__PURE__ */ e(i, { size: "16", glyph: /* @__PURE__ */ e(B, {}) })
        }
      ),
      m && /* @__PURE__ */ e(
        s,
        {
          size: "small",
          "aria-label": C,
          onClick: m,
          icon: /* @__PURE__ */ e(i, { size: "16", glyph: /* @__PURE__ */ e(j, {}) })
        }
      )
    ] })
  ] });
}
export {
  J as default
};
//# sourceMappingURL=RightSidebarHeader.js.map
