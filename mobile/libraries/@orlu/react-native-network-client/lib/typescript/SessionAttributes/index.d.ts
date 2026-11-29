export type SessionAttributeField = {
    name: string;
    type: string;
    ttl_seconds?: number;
    grace_period_seconds?: number;
};
export declare const setSessionAttributesEnabled: (serverUrl: string, enabled: boolean) => void;
export declare const removeSessionAttributesServer: (serverUrl: string) => void;
export declare const setSessionAttributesManifest: (serverUrl: string, manifest: SessionAttributeField[]) => void;
export declare const upsertSessionAttributesField: (serverUrl: string, field: SessionAttributeField) => void;
export declare const removeSessionAttributesField: (serverUrl: string, name: string) => void;
export declare const setSessionAttributesStableValues: (values: Record<string, string>) => void;
export declare const getSessionAttributesHeader: (serverUrl: string) => string | undefined;
//# sourceMappingURL=index.d.ts.map