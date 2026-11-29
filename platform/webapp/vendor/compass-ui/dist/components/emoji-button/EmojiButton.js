import { jsx as s } from "react/jsx-runtime";
import { toKebab as b } from "../../utils/string.js";
import f from "../emoji/Emoji.js";
import o from "./EmojiButton.module.scss.js";
const C = {
  "x-small": "12",
  small: "20",
  medium: "24",
  large: "28"
};
function x({
  className: e = "",
  emoji: i,
  size: a = "small",
  padding: m = "default",
  active: n = !1,
  toggled: t,
  type: l = "button",
  ...r
}) {
  const c = o[`emoji-button--size-${b(a)}`], u = m === "compact" ? o["emoji-button--padding-compact"] : "", d = n ? o["emoji-button--active"] : "", j = t ? o["emoji-button--toggled"] : "", p = [
    o["emoji-button"],
    c,
    u,
    d,
    j,
    e
  ].filter(Boolean).join(" ");
  return /* @__PURE__ */ s(
    "button",
    {
      type: l,
      className: p,
      "aria-pressed": t !== void 0 ? t : void 0,
      ...r,
      children: /* @__PURE__ */ s("span", { className: o["emoji-button__emoji"], children: /* @__PURE__ */ s(f, { emoji: i, size: C[a] }) })
    }
  );
}
export {
  C as EMOJI_BUTTON_EMOJI_SIZES,
  x as default
};
//# sourceMappingURL=EmojiButton.js.map
