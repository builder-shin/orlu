import { jsx as e, jsxs as l } from "react/jsx-runtime";
import t from "../icon/Icon.js";
import w from "../icon-button/IconButton.js";
import { usePopoverTransition as _ } from "../../hooks/use-popover-transition.js";
import __B from "@orlu/compass-icons/components/link-variant.js";const B=__B&&__B.default?__B.default:__B;
import __C from "@orlu/compass-icons/components/download-outline.js";const C=__C&&__C.default?__C.default:__C;
import __D from "@orlu/compass-icons/components/menu-down.js";const D=__D&&__D.default?__D.default:__D;
import __R from "@orlu/compass-icons/components/menu-right.js";const R=__R&&__R.default?__R.default:__R;
import { useRef as p, useEffect as x } from "react";
import i from "./ImagePreview.module.scss.js";
function G({
  src: h,
  alt: b = "",
  collapsed: r = !1,
  onToggleCollapse: m,
  onCopyLink: u,
  onDownload: f,
  aspectRatio: g = "16:9",
  className: y = "",
  showLabel: N = "Show Image preview",
  showAriaLabel: k = "Show image preview",
  collapseLabel: I = "Collapse image preview",
  copyLinkLabel: z = "Copy link",
  downloadLabel: j = "Download"
}) {
  const a = _(!r), n = _(r), s = p(null), c = p(null), o = p(!1), d = (v) => {
    (v.key === "Enter" || v.key === " ") && (o.current = !0);
  };
  x(() => {
    if (o.current) {
      if (r) {
        if (!n.mounted || !s.current) return;
        o.current = !1, s.current.focus();
        return;
      }
      !a.mounted || !c.current || (o.current = !1, c.current.focus());
    }
  }, [r, a.mounted, n.mounted]);
  const T = [
    i["image-preview"],
    r ? i["image-preview--collapsed"] : "",
    g === "4:3" ? i["image-preview--ratio-4-3"] : "",
    g === "1:1" ? i["image-preview--ratio-1-1"] : "",
    y
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ e("div", { className: T, children: /* @__PURE__ */ l("div", { className: i["image-preview__stage"], children: [
    n.mounted && /* @__PURE__ */ e(
      "button",
      {
        ref: s,
        type: "button",
        className: [
          i["image-preview__collapsed-trigger"],
          n.visible ? i["image-preview__collapsed-trigger--visible"] : ""
        ].filter(Boolean).join(" "),
        onClick: m,
        onKeyDown: d,
        "aria-label": k,
        children: /* @__PURE__ */ l("span", { className: i["image-preview__show-label"], children: [
          /* @__PURE__ */ e(
            "span",
            {
              className: i["image-preview__show-icon"],
              "aria-hidden": "true",
              children: /* @__PURE__ */ e(t, { size: "12", glyph: /* @__PURE__ */ e(R, {}) })
            }
          ),
          N
        ] })
      }
    ),
    a.mounted && /* @__PURE__ */ l(
      "div",
      {
        className: [
          i["image-preview__frame"],
          a.visible ? i["image-preview__frame--visible"] : ""
        ].filter(Boolean).join(" "),
        children: [
          /* @__PURE__ */ e("div", { className: i["image-preview__media"], children: /* @__PURE__ */ e(
            "img",
            {
              src: h,
              alt: b,
              className: i["image-preview__img"]
            }
          ) }),
          m != null && /* @__PURE__ */ e(
            "button",
            {
              ref: c,
              type: "button",
              className: i["image-preview__collapse-btn"],
              onClick: m,
              onKeyDown: d,
              "aria-label": I,
              children: /* @__PURE__ */ e(t, { size: "16", glyph: /* @__PURE__ */ e(D, {}) })
            }
          ),
          /* @__PURE__ */ l("div", { className: i["image-preview__actions"], children: [
            u != null && /* @__PURE__ */ e(
              w,
              {
                size: "small",
                padding: "compact",
                "aria-label": z,
                icon: /* @__PURE__ */ e(t, { size: "16", glyph: /* @__PURE__ */ e(B, {}) }),
                onClick: u
              }
            ),
            f != null && /* @__PURE__ */ e(
              w,
              {
                size: "small",
                padding: "compact",
                "aria-label": j,
                icon: /* @__PURE__ */ e(t, { size: "16", glyph: /* @__PURE__ */ e(C, {}) }),
                onClick: f
              }
            )
          ] })
        ]
      }
    )
  ] }) });
}
export {
  G as default
};
//# sourceMappingURL=ImagePreview.js.map
