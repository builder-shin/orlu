// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type AppCallValues = {
    [name: string]: any;
};

export type AppCall = {
    path: string;
    expand?: AppExpand;
    state?: any;
};

export type AppCallRequest = AppCall & {
    context: AppContext;
    values?: AppCallValues;
    raw_command?: string;
    selected_field?: string;
    query?: string;
};

export type AppCallResponseType = string;

export type AppCallResponse<Res = unknown> = {
    type: AppCallResponseType;
    text?: string;
    data?: Res;
    navigate_to_url?: string;
    use_external_browser?: boolean;
    call?: AppCall;
    form?: AppForm;
    app_metadata?: AppMetadataForClient;
};

export type AppMetadataForClient = {
    bot_user_id: string;
    bot_username: string;
};

export type AppContext = {
    app_id: string;
    location?: string;
    acting_user_id?: string;
    user_id?: string;
    channel_id?: string;
    team_id?: string;
    post_id?: string;
    root_id?: string;
    props?: AppContextProps;
    user_agent?: string;
    track_as_submit?: boolean;
};

export type AppContextProps = {
    [name: string]: string;
};

export type AppExpandLevel =
    '' |
    'none' |
    'summary' |
    '+summary' |
    'all' |
    '+all' |
    'id';

export type AppExpand = {
    app?: AppExpandLevel;
    acting_user?: AppExpandLevel;
    acting_user_access_token?: AppExpandLevel;
    channel?: AppExpandLevel;
    config?: AppExpandLevel;
    mentioned?: AppExpandLevel;
    parent_post?: AppExpandLevel;
    post?: AppExpandLevel;
    root_post?: AppExpandLevel;
    team?: AppExpandLevel;
    user?: AppExpandLevel;
    locale?: AppExpandLevel;
};

export type AppForm = {
    title?: string;
    header?: string;
    footer?: string;
    icon?: string;
    submit_label?: string;
    submit_buttons?: string;
    cancel_button?: boolean;
    submit_on_cancel?: boolean;
    fields?: AppField[];

    // source is used in 2 cases:
    //   - if submit is not set, it is used to fetch the submittable form from
    //     the app.
    //   - if a select field change triggers a refresh, the form is refreshed
    //     from source.
    source?: AppCall;

    // submit is called when one of the submit buttons is pressed, or the
    // command is executed.
    submit?: AppCall;

    depends_on?: string[];
};

export type AppFormValue = string | string[] | AppSelectOption | AppSelectOption[] | boolean | null;

export type AppFormValues = {[name: string]: AppFormValue};

export type AppSelectOption = {
    label: string;
    value: string;
    icon_data?: string;
};

export function isAppSelectOption(v: unknown): v is AppSelectOption {
    if (typeof v !== 'object' || v === null) {
        return false;
    }

    const option = v as AppSelectOption;

    if (typeof option.label !== 'string' || typeof option.value !== 'string') {
        return false;
    }

    if (option.icon_data !== undefined && typeof option.icon_data !== 'string') {
        return false;
    }

    return true;
}

export type AppFieldType = string;

// DateTime field configuration
export type CollapsibleConfig = {
    fields?: AppField[]; // Child fields grouped inside this collapsible section
    expanded?: boolean; // Whether the section starts expanded (default: true)
    bordered?: boolean; // Whether the section renders with a border (default: true)
};

export type DateTimeConfig = {
    min_date?: string; // Minimum allowed date (ISO date, datetime, or relative like "+2H", "today")
    max_date?: string; // Maximum allowed date (ISO date, datetime, or relative like "+7d", "tomorrow")
    time_interval?: number; // Minutes between time options (default: 60)
    location_timezone?: string; // IANA timezone for display (e.g., "America/Denver", "Asia/Tokyo")
    manual_time_entry?: boolean; // Allow text entry for time
};

export type MatrixConfig = {
    rows: AppSelectOption[];
    columns: AppSelectOption[];
    row_selection?: 'multiple' | 'single';
};

// This should go in mattermost-redux
export type AppField = {

    // Name is the name of the JSON field to use.
    name: string;
    type: AppFieldType;
    is_required?: boolean;
    readonly?: boolean;

    // Present (default) value of the field
    value?: AppFormValue;

    description?: string;

    label?: string;
    hint?: string;
    position?: number;

    modal_label?: string;

    // Select props
    refresh?: boolean;
    options?: AppSelectOption[];
    multiselect?: boolean;
    lookup?: AppCall;

    // File props
    allow_multiple?: boolean;

    // Text props
    subtype?: string;
    min_length?: number;
    max_length?: number;

    // Date/datetime configuration
    datetime_config?: DateTimeConfig;

    // Collapsible section config. A field of type 'collapsible' groups child
    // fields behind an expandable title and contributes no value of its own.
    collapsible_config?: CollapsibleConfig;
    label_position?: 'before' | 'after';
    matrix_config?: MatrixConfig;

    // Action button props
    action_button_url?: string;
    action_button_context?: Record<string, string>;
};

export type AutocompleteSuggestion = {
    suggestion: string;
    complete?: string;
    description?: string;
    hint?: string;
    iconData?: string;
};

export type AutocompleteSuggestionWithComplete = AutocompleteSuggestion & {
    complete: string;
};

export type AutocompleteElement = AppField;
export type AutocompleteStaticSelect = AutocompleteElement & {
    options: AppSelectOption[];
};

export type AutocompleteDynamicSelect = AutocompleteElement;

export type AutocompleteUserSelect = AutocompleteElement;

export type AutocompleteChannelSelect = AutocompleteElement;

export type FormResponseData = {
    errors?: {
        [field: string]: string;
    };
};

export type AppLookupResponse = {
    items: AppSelectOption[];
};
