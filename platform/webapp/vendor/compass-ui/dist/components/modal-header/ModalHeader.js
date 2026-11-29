import { jsxs as l, jsx as a } from "react/jsx-runtime";
import __g from "@orlu/compass-icons/components/close.js";const g=__g&&__g.default?__g.default:__g;
import __j from "@orlu/compass-icons/components/arrow-left.js";const j=__j&&__j.default?__j.default:__j;
import _ from "../icon/Icon.js";
import t from "../icon-button/IconButton.js";
import { mergeClassNames as x } from "../../utils/props.js";
import e from "./ModalHeader.module.scss.js";
function q({
  className: N = "",
  title: d,
  subtitle: s,
  subtitlePlacement: f = "below",
  hideTitle: o = !1,
  titleId: i,
  showBackButton: b = !1,
  onBack: p,
  backLabel: u = "Go back",
  backButtonProps: v,
  onClose: y,
  closeLabel: C = "Close",
  closeButtonProps: r,
  divider: k = !0,
  headerAction: w,
  headerSlot: m
}) {
  const c = !o && d != null, n = c && s != null, h = f === "beside" && n;
  return /* @__PURE__ */ l(
    "div",
    {
      className: [
        e["modal-header"],
        !k && e["modal-header--no-divider"],
        o && e["modal-header--close-only"],
        m && e["modal-header--has-slot"],
        N
      ].filter(Boolean).join(" "),
      children: [
        /* @__PURE__ */ l("div", { className: e["modal-header__content"], children: [
          c ? /* @__PURE__ */ l("div", { className: e["modal-header__titles"], children: [
            /* @__PURE__ */ l("div", { className: e["modal-header__primary"], children: [
              b && /* @__PURE__ */ a(
                t,
                {
                  ...v,
                  "aria-label": u,
                  icon: /* @__PURE__ */ a(_, { glyph: /* @__PURE__ */ a(j, {}), size: "20" }),
                  onClick: p
                }
              ),
              /* @__PURE__ */ a("h2", { id: i, className: e["modal-header__title"], children: d }),
              h && /* @__PURE__ */ l("div", { className: e["modal-header__subtitle-beside"], children: [
                /* @__PURE__ */ a(
                  "span",
                  {
                    className: e["modal-header__subtitle-divider"],
                    "aria-hidden": !0
                  }
                ),
                /* @__PURE__ */ a("p", { className: e["modal-header__subtitle"], children: s })
              ] })
            ] }),
            n && !h && /* @__PURE__ */ a("p", { className: e["modal-header__subtitle"], children: s })
          ] }) : i != null && d != null ? /* @__PURE__ */ a("h2", { id: i, className: e["modal-header__title-sr"], children: d }) : null,
          /* @__PURE__ */ l("div", { className: e["modal-header__actions"], children: [
            w,
            /* @__PURE__ */ a(
              t,
              {
                ...r,
                "aria-label": C,
                className: x(
                  e["modal-header__close"],
                  r == null ? void 0 : r.className
                ),
                icon: /* @__PURE__ */ a(_, { glyph: /* @__PURE__ */ a(g, {}), size: "20" }),
                onClick: y
              }
            )
          ] })
        ] }),
        m && /* @__PURE__ */ a("div", { className: e["modal-header__slot"], children: m })
      ]
    }
  );
}
export {
  q as default
};
//# sourceMappingURL=ModalHeader.js.map
