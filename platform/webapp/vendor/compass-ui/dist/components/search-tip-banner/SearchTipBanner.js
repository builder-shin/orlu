import { jsxs as l, jsx as e, Fragment as p } from "react/jsx-runtime";
import h from "../icon-button/IconButton.js";
import b from "../icon/Icon.js";
import { ShortcutTagGroup as f } from "../shortcut-tag/ShortcutTag.js";
import __d from "@orlu/compass-icons/components/close.js";const d=__d&&__d.default?__d.default:__d;
import a from "./SearchTipBanner.module.scss.js";
function j({
  prefix: n = "Tip: Try",
  suffix: i = "to search this channel",
  shortcutKeys: t = [{ label: "⌘" }, { label: "Shift" }, { label: "F" }],
  onDismiss: r,
  dismissLabel: s = "Dismiss tip",
  className: o = "",
  children: c
}) {
  return /* @__PURE__ */ l(
    "div",
    {
      className: [a["search-tip-banner"], o].filter(Boolean).join(" "),
      children: [
        /* @__PURE__ */ e("div", { className: a["search-tip-banner__content"], children: c ?? /* @__PURE__ */ l(p, { children: [
          /* @__PURE__ */ e("span", { className: a["search-tip-banner__text"], children: n }),
          /* @__PURE__ */ e(
            f,
            {
              labels: t.map((m) => m.label),
              size: "medium"
            }
          ),
          /* @__PURE__ */ e("span", { className: a["search-tip-banner__text"], children: i })
        ] }) }),
        r != null && /* @__PURE__ */ e(
          h,
          {
            "aria-label": s,
            size: "small",
            icon: /* @__PURE__ */ e(b, { size: "16", glyph: /* @__PURE__ */ e(d, {}) }),
            onClick: r
          }
        )
      ]
    }
  );
}
export {
  j as default
};
//# sourceMappingURL=SearchTipBanner.js.map
