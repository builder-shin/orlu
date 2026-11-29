import { jsx as e, jsxs as a } from "react/jsx-runtime";
import __p from "@orlu/compass-icons/components/arrow-back-ios.js";const p=__p&&__p.default?__p.default:__p;
import ___ from "@orlu/compass-icons/components/mattermost.js";const _=___&&___.default?___.default:___;
import n from "../icon/Icon.js";
import f from "../icon-button/IconButton.js";
import u from "../tag/Tag.js";
import o from "./AdminConsoleHeader.module.scss.js";
function x({
  title: i,
  showBack: r = !1,
  ariaLabelBack: s = "Go back",
  onBackClick: c,
  enterpriseBadge: m = !1,
  enterpriseBadgeLabel: d = "Enterprise",
  trailing: l,
  className: t = ""
}) {
  const h = m ? /* @__PURE__ */ e(
    u,
    {
      label: d,
      size: "x-small",
      leadingIcon: /* @__PURE__ */ e(n, { size: "12", glyph: /* @__PURE__ */ e(_, {}) })
    }
  ) : null;
  return /* @__PURE__ */ e(
    "header",
    {
      className: [o["admin-console-header"], t].join(" ").trim(),
      children: /* @__PURE__ */ a("div", { className: o["admin-console-header__row"], children: [
        r && /* @__PURE__ */ e("div", { className: o["admin-console-header__back"], children: /* @__PURE__ */ e(
          f,
          {
            type: "button",
            style: "default",
            size: "medium",
            className: o["admin-console-header__back-button"],
            "aria-label": s,
            onClick: c,
            icon: /* @__PURE__ */ e(n, { size: "20", glyph: /* @__PURE__ */ e(p, {}) })
          }
        ) }),
        /* @__PURE__ */ a("div", { className: o["admin-console-header__title-row"], children: [
          /* @__PURE__ */ a("div", { className: o["admin-console-header__intro"], children: [
            /* @__PURE__ */ e("h1", { className: o["admin-console-header__title"], children: i }),
            h
          ] }),
          l != null ? /* @__PURE__ */ e("div", { className: o["admin-console-header__trailing"], children: l }) : null
        ] })
      ] })
    }
  );
}
export {
  x as default
};
//# sourceMappingURL=AdminConsoleHeader.js.map
