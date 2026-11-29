import { jsxs as t, jsx as e } from "react/jsx-runtime";
import d from "../tag/Tag.js";
import s from "./MessageHeader.module.scss.js";
function c({
  username: a,
  timestamp: r,
  isBot: m = !1,
  botLabel: l = "Bot"
}) {
  return /* @__PURE__ */ t("div", { className: s["message-header"], children: [
    /* @__PURE__ */ e("span", { className: s["message-header__username"], children: a }),
    m && /* @__PURE__ */ e(d, { label: l }),
    /* @__PURE__ */ e("span", { className: s["message-header__timestamp"], children: r })
  ] });
}
export {
  c as default
};
//# sourceMappingURL=MessageHeader.js.map
