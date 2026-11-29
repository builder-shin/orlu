import { jsx as a, jsxs as d } from "react/jsx-runtime";
import e from "./ChannelInfoMsgHeader.module.scss.js";
function _({
  channelName: l,
  onChannelClick: s,
  tabs: r,
  teamName: i,
  className: c = ""
}) {
  const t = l != null && l !== "" ? [{ label: l, onClick: s }] : r ?? [{ label: "Spec Reviews", active: !0 }], h = [e["channel-info-msg-header"], c].filter(Boolean).join(" ");
  return /* @__PURE__ */ a("div", { className: h, children: /* @__PURE__ */ d("div", { className: e["channel-info-msg-header__container"], children: [
    t.map((n, o) => /* @__PURE__ */ a(
      "div",
      {
        className: [
          e["channel-info-msg-header__tab-area"],
          n.active ? e["channel-info-msg-header__tab-area--active"] : ""
        ].filter(Boolean).join(" "),
        children: /* @__PURE__ */ a(
          "button",
          {
            type: "button",
            className: [
              e["channel-info-msg-header__tab"],
              n.active ? e["channel-info-msg-header__tab--active"] : ""
            ].filter(Boolean).join(" "),
            onClick: n.onClick,
            children: n.label
          }
        )
      },
      typeof n.label == "string" ? `${n.label}-${o}` : o
    )),
    i != null && i !== "" && /* @__PURE__ */ a("div", { className: e["channel-info-msg-header__team"], children: /* @__PURE__ */ a("span", { className: e["channel-info-msg-header__team-name"], children: i }) })
  ] }) });
}
export {
  _ as default
};
//# sourceMappingURL=ChannelInfoMsgHeader.js.map
