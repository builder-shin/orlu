import { jsx as t } from "react/jsx-runtime";
import __f from "@orlu/compass-icons/components/check-circle.js";const f=__f&&__f.default?__f.default:__f;
import __p from "@orlu/compass-icons/components/circle-outline.js";const p=__p&&__p.default?__p.default:__p;
import __u from "@orlu/compass-icons/components/clock.js";const u=__u&&__u.default?__u.default:__u;
import __d from "@orlu/compass-icons/components/minus-circle.js";const d=__d&&__d.default?__d.default:__d;
import { toKebab as l } from "../../utils/string.js";
import o from "./StatusBadge.module.scss.js";
const C = {
  "xx-small": 10,
  "x-small": 12,
  small: 16,
  medium: 20,
  large: 32
}, b = {
  online: f,
  away: u,
  "do-not-disturb": d,
  offline: p
};
function O({
  className: e = "",
  size: a = "x-small",
  status: s = "online"
}) {
  const n = o[`status-badge--size-${l(a)}`], i = o[`status-badge--status-${l(s)}`], r = [o["status-badge"], n, i, e].filter(Boolean).join(" "), c = C[a], m = b[s];
  return /* @__PURE__ */ t("span", { className: r, role: "img", "aria-label": s, children: /* @__PURE__ */ t("span", { className: o["status-badge__glyph"], children: /* @__PURE__ */ t(m, { size: c }) }) });
}
export {
  O as default
};
//# sourceMappingURL=StatusBadge.js.map
