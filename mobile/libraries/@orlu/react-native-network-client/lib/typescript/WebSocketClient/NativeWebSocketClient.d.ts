import { type TurboModule } from "react-native";
import type { Double, Int32, UnsafeObject } from "react-native/Libraries/Types/CodegenTypes";
type ClientP12Configuration = Readonly<{
    path: string;
    password?: string;
}>;
type WebSocketClientConfiguration = Readonly<{
    headers?: UnsafeObject;
    timeoutInterval?: Double;
    enableCompression?: boolean;
    clientP12Configuration?: ClientP12Configuration;
    trustSelfSignedServerCertificate?: boolean;
}>;
export declare enum WebSocketEvents {
    OPEN_EVENT = "WebSocketClient-Open",
    CLOSE_EVENT = "WebSocketClient-Close",
    ERROR_EVENT = "WebSocketClient-Error",
    MESSAGE_EVENT = "WebSocketClient-Message",
    READY_STATE_EVENT = "WebSocketClient-ReadyState"
}
export declare enum WebSocketReadyState {
    CONNECTING = 0,
    OPEN = 1,
    CLOSING = 2,
    CLOSED = 3
}
export interface Spec extends TurboModule {
    addListener: (eventType: string) => void;
    removeListeners: (count: Int32) => void;
    ensureClientFor: (url: string, config?: WebSocketClientConfiguration) => Promise<void>;
    createClientFor: (url: string, config?: WebSocketClientConfiguration) => Promise<void>;
    connectFor: (url: string) => Promise<void>;
    disconnectFor(url: string): Promise<void>;
    sendDataFor(url: string, data: string): Promise<void>;
    sendBinaryDataFor(url: string, data: string): Promise<void>;
    invalidateClientFor(url: string): Promise<void>;
}
declare const _default: Spec;
export default _default;
//# sourceMappingURL=NativeWebSocketClient.d.ts.map