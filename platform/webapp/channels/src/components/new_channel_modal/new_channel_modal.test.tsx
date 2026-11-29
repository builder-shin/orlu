// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import React from 'react';

import type {Channel} from '@mattermost/types/channels';
import type {PropertyField} from '@mattermost/types/properties';
import type {DeepPartial} from '@mattermost/types/utilities';

import {createChannel} from 'mattermost-redux/actions/channels';
import {Client4} from 'mattermost-redux/client';
import Permissions from 'mattermost-redux/constants/permissions';

import useChannelAttributes from 'components/common/hooks/useChannelAttributes';
import useClassificationMarkings from 'components/common/hooks/useClassificationMarkings';
import {clearPropertyFieldOptionWalks} from 'components/property_fields/graph/page_all_access_control_field_options';
import {clearGraphOptionNameCache} from 'components/property_fields/graph/use_graph_option_names';

import {
    renderWithContext,
    screen,
    userEvent,
    waitFor,
    fireEvent,
} from 'tests/react_testing_utils';
import {cleanUpUrlable} from 'utils/url';

import type {GlobalState} from 'types/store';

import NewChannelModal from './new_channel_modal';

jest.mock('actions/views/channel', () => ({
    switchToChannel: jest.fn((channel) => ({type: 'SWITCH_TO_CHANNEL', channel})),
}));

jest.mock('actions/views/modals', () => ({
    closeModal: jest.fn((id) => ({type: 'CLOSE_MODAL', modalId: id})),
    openModal: jest.fn(() => ({type: 'OPEN_MODAL'})),
}));

jest.mock('mattermost-redux/actions/channels');
jest.mock('components/common/hooks/useClassificationMarkings', () => ({
    __esModule: true,
    default: jest.fn(() => ({available: false, loading: false, channelField: null, levels: []})),
}));
jest.mock('components/common/hooks/useChannelAttributes', () => ({
    __esModule: true,
    default: jest.fn(() => ({enabled: false, loading: false, failed: false, fields: []})),
}));

const mockedUseClassificationMarkings = useClassificationMarkings as jest.MockedFunction<typeof useClassificationMarkings>;
const mockedUseChannelAttributes = useChannelAttributes as jest.MockedFunction<typeof useChannelAttributes>;

describe('components/new_channel_modal', () => {
    const initialState: DeepPartial<GlobalState> = {
        entities: {
            general: {
                config: {
                    UseAnonymousURLs: 'false',
                },
            },
            channels: {
                currentChannelId: 'current_channel_id',
                channels: {
                    current_channel_id: {
                        id: 'current_channel_id',
                        display_name: 'Current channel',
                        name: 'current_channel',
                    },
                },
                roles: {
                    current_channel_id: new Set([
                        'channel_user',
                        'channel_admin',
                    ]),
                },
            },
            teams: {
                currentTeamId: 'current_team_id',
                myMembers: {
                    current_team_id: {
                        roles: 'team_user team_admin',
                    },
                },
                teams: {
                    current_team_id: {
                        id: 'current_team_id',
                        description: 'Curent team description',
                        name: 'current-team',
                    },
                },
            },
            preferences: {
                myPreferences: {},
            },
            users: {
                currentUserId: 'current_user_id',
                profiles: {
                    current_user_id: {roles: 'system_admin system_user'},
                },
            },
            roles: {
                roles: {
                    channel_admin: {
                        permissions: [],
                    },
                    channel_user: {
                        permissions: [],
                    },
                    team_admin: {
                        permissions: [],
                    },
                    team_user: {
                        permissions: [Permissions.CREATE_PRIVATE_CHANNEL],
                    },
                    system_admin: {
                        permissions: [Permissions.CREATE_PUBLIC_CHANNEL],
                    },
                    system_user: {
                        permissions: [],
                    },
                },
            },
        },
    };

    test('should match component state with given props', () => {
        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        const heading = screen.getByRole('heading');
        expect(heading).toBeInTheDocument();
        expect(heading).toHaveAttribute('id', 'genericModalLabel');
        expect(heading.parentElement).toHaveClass('GenericModal__header');
        expect(heading).toHaveTextContent('Create a new channel');

        const channelNameHeading = screen.getByText('Channel name');
        expect(channelNameHeading).toBeInTheDocument();
        expect(channelNameHeading).toHaveClass('Input_legend Input_legend___focus');

        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');
        expect(channelNameInput).toHaveAttribute('type', 'text');
        expect(channelNameInput).toHaveAttribute('name', 'new-channel-modal-name');
        expect(channelNameInput).toHaveAttribute('id', 'input_new-channel-modal-name');
        expect(channelNameInput).toHaveClass('Input form-control medium new-channel-modal-name-input Input__focus');

        const editUrl = screen.getByText('Edit');
        expect(editUrl).toBeInTheDocument();
        expect(editUrl).toHaveClass('url-input-button-label');
        expect(editUrl.parentElement).toHaveClass('url-input-button');

        const publicChannelSvg = screen.getByLabelText('Globe Circle Solid Icon');
        expect(publicChannelSvg).toBeInTheDocument();

        const publicChannelHeading = screen.getByText('Public Channel');
        expect(publicChannelHeading).toBeInTheDocument();
        expect(publicChannelHeading.nextSibling).toHaveTextContent('Anyone can join');

        const privateChannelSvg = screen.getByLabelText('Lock Circle Solid Icon');
        expect(privateChannelSvg).toBeInTheDocument();

        const privateChannelHeading = screen.getByText('Private Channel');
        expect(privateChannelHeading).toBeInTheDocument();
        expect(privateChannelHeading.nextSibling).toHaveTextContent('Only invited members');

        const purposeTextArea = screen.getByLabelText('Channel Purpose');
        expect(purposeTextArea).toBeInTheDocument();
        expect(purposeTextArea).toHaveClass('Input form-control medium');

        const purposeDesc = screen.getByText('This will be displayed when browsing for channels.');
        expect(purposeDesc).toBeInTheDocument();

        const cancelButton = screen.getByText('Cancel');
        expect(cancelButton).toBeInTheDocument();
        expect(cancelButton).toHaveClass('btn-tertiary');

        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeInTheDocument();
        expect(createChannelButton).toHaveClass('btn-primary');
        expect(createChannelButton).toBeDisabled();
    });

    test('should handle display name change', async () => {
        const value = 'Channel name';

        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, value);

        // Display name should have been updated
        expect(channelNameInput).toHaveAttribute('value', value);

        // URL should have been changed according to display name
        const urlInputLabel = screen.getByTestId('urlInputLabel');
        expect(urlInputLabel).toHaveTextContent(cleanUpUrlable(value));
    });

    test('should handle url change', async () => {
        const value = 'Channel name';

        const url = 'channel-name-new';

        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, value);
        const urlInputLabel = screen.getByTestId('urlInputLabel');
        expect(urlInputLabel).toHaveTextContent(cleanUpUrlable(value));

        // Change URL
        const editUrl = screen.getByText('Edit');
        expect(editUrl).toBeInTheDocument();

        await userEvent.click(editUrl);

        const editUrlInput = screen.getByTestId('channelURLInput');
        await userEvent.clear(editUrlInput);
        await userEvent.type(editUrlInput, url);

        // Tab out of the input since it saves on blur
        await userEvent.tab();

        // URL should have been updated
        await waitFor(() => {
            expect(screen.queryByText(url, {exact: false})).toBeInTheDocument();
        });

        // Change display name again
        await userEvent.type(channelNameInput, `${value} updated`);

        // URL should NOT be updated
        expect(screen.getByText(url, {exact: false})).toBeInTheDocument();
    });

    test('should handle type changes', async () => {
        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change type to private
        const privateChannel = screen.getByText('Private Channel');
        expect(privateChannel).toBeInTheDocument();

        await userEvent.click(privateChannel);

        // Type should have been updated to private
        expect(privateChannel.parentElement?.nextSibling?.firstChild).toHaveAttribute('aria-label', 'Check Circle Icon');

        // Change type to public
        const publicChannel = screen.getByText('Public Channel');
        expect(publicChannel).toBeInTheDocument();

        await userEvent.click(publicChannel);

        // Type should have been updated to public
        expect(publicChannel.parentElement?.nextSibling?.firstChild).toHaveAttribute('aria-label', 'Check Circle Icon');
    });

    test('should handle purpose changes', async () => {
        const value = 'Purpose';

        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change purpose
        const ChannelPurposeTextArea = screen.getByLabelText('Channel Purpose');
        expect(ChannelPurposeTextArea).toBeInTheDocument();

        // Simulate user interaction with purpose field including focus/blur for validation - fireEvent used because userEvent doesn't have direct focus/blur methods
        fireEvent.focus(ChannelPurposeTextArea);
        await userEvent.clear(ChannelPurposeTextArea);
        await userEvent.type(ChannelPurposeTextArea, value);
        fireEvent.blur(ChannelPurposeTextArea);

        // Purpose should have been updated
        expect(ChannelPurposeTextArea).toHaveValue(value);
    });

    test('should enable confirm button when having valid display name, url and type', async () => {
        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Confirm button should be disabled
        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeInTheDocument();
        expect(createChannelButton).toBeDisabled();

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, 'Channel name');

        // Change type to private
        const privateChannel = screen.getByText('Private Channel');
        expect(privateChannel).toBeInTheDocument();

        await userEvent.click(privateChannel);

        // Confirm button should be enabled
        expect(createChannelButton).toBeEnabled();
    });

    test('should disable confirm button when display name in error', async () => {
        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, 'Channel name');

        // Change type to private
        const privateChannel = screen.getByText('Private Channel');
        expect(privateChannel).toBeInTheDocument();

        await userEvent.click(privateChannel);

        // Confirm button should be enabled
        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeEnabled();

        // Change display name to invalid
        await userEvent.clear(channelNameInput);

        // Confirm button should be disabled
        expect(createChannelButton).toBeDisabled();
    });

    test('should disable confirm button when url in error', async () => {
        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, 'Channel name');

        // Change type to private
        const privateChannel = screen.getByText('Private Channel');
        expect(privateChannel).toBeInTheDocument();

        await userEvent.click(privateChannel);

        // Confirm button should be enabled
        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeEnabled();

        // Change url to invalid
        const editUrl = screen.getByText('Edit');
        expect(editUrl).toBeInTheDocument();

        await userEvent.click(editUrl);

        const editUrlInput = screen.getByTestId('channelURLInput');
        await userEvent.clear(editUrlInput);
        await userEvent.type(editUrlInput, 'c-');

        // Confirm button should be disabled
        expect(createChannelButton).toBeDisabled();
    });

    test('should disable confirm button when server error', async () => {
        // Mock createChannel to return an error
        (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({error: {message: 'Something went wrong. Please try again.'}}));

        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Confirm button should be disabled
        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeDisabled();

        // Change display name
        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, 'Channel name');

        // Change type to private
        const privateChannel = screen.getByText('Private Channel');
        expect(privateChannel).toBeInTheDocument();

        await userEvent.click(privateChannel);

        // Confirm button should be enabled
        expect(createChannelButton).toBeEnabled();

        // Submit
        await userEvent.click(createChannelButton);

        // Wait for async state updates
        await waitFor(() => {
            const serverError = screen.getByText('Something went wrong. Please try again.');
            expect(serverError).toBeInTheDocument();
        });
        expect(createChannelButton).toBeDisabled();
    });

    test('should request team creation on submit', async () => {
        const name = 'Channel name';

        renderWithContext(
            <NewChannelModal/>,
            initialState,
        );

        // Confirm button should be disabled
        const createChannelButton = screen.getByText('Create channel');
        expect(createChannelButton).toBeDisabled();

        // Enter data

        const channelNameInput = screen.getByPlaceholderText('Enter a name for your new channel');
        expect(channelNameInput).toBeInTheDocument();
        expect(channelNameInput).toHaveAttribute('value', '');

        await userEvent.type(channelNameInput, name);

        // Display name should be updated
        expect(channelNameInput).toHaveValue(name);

        // Confirm button should be enabled
        expect(createChannelButton).toBeEnabled();

        // Submit
        await userEvent.click(createChannelButton);

        // Request should be sent
        expect(createChannel).toHaveBeenCalledWith({
            create_at: 0,
            creator_id: '',
            delete_at: 0,
            display_name: name,
            group_constrained: false,
            header: '',
            id: '',
            last_post_at: 0,
            last_root_post_at: 0,
            name: 'channel-name',
            purpose: '',
            scheme_id: '',
            team_id: 'current_team_id',
            type: 'O',
            update_at: 0,
        }, '');
    });

    // ---------------------------------------------------------------
    // Discoverable Private Channels — toggle in Create modal
    // ---------------------------------------------------------------

    describe('Discoverable toggle', () => {
        const stateWithDiscoverable: DeepPartial<GlobalState> = {
            ...initialState,
            entities: {
                ...initialState.entities,
                general: {
                    ...initialState.entities!.general,
                    config: {
                        ...initialState.entities!.general!.config,
                        FeatureFlagDiscoverableChannels: 'true',
                    },
                },
                roles: {
                    roles: {
                        ...initialState.entities!.roles!.roles,
                        team_user: {
                            permissions: [
                                Permissions.CREATE_PRIVATE_CHANNEL,
                                Permissions.MANAGE_PRIVATE_CHANNEL_DISCOVERABILITY,
                            ],
                        },
                    },
                },
            },
        };

        test('does not render when channel type is public', async () => {
            renderWithContext(<NewChannelModal/>, stateWithDiscoverable);

            // Default state on this fixture is Public — the toggle should be absent.
            expect(screen.queryByTestId('new-channel-discoverable-section')).not.toBeInTheDocument();
        });

        test('does not render when feature flag is off', async () => {
            renderWithContext(<NewChannelModal/>, initialState);

            await userEvent.click(screen.getByText('Private Channel'));
            expect(screen.queryByTestId('new-channel-discoverable-section')).not.toBeInTheDocument();
        });

        test('renders once Private is selected and FF is on', async () => {
            renderWithContext(<NewChannelModal/>, stateWithDiscoverable);

            await userEvent.click(screen.getByText('Private Channel'));
            expect(screen.getByTestId('new-channel-discoverable-section')).toBeInTheDocument();
            expect(screen.getByText(/Discoverable \(Users can request to join\)/)).toBeInTheDocument();
            expect(screen.getByText(/Browse Channels, the channel switcher, and shared permalinks/)).toBeInTheDocument();
        });

        test('checked toggle sends discoverable: true to createChannel', async () => {
            (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({data: {id: 'new_channel_id'}}));

            renderWithContext(<NewChannelModal/>, stateWithDiscoverable);

            await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My channel');
            await userEvent.click(screen.getByText('Private Channel'));

            // Toggle the discoverable switch on
            await userEvent.click(screen.getByTestId('newChannelDiscoverableToggle'));

            await userEvent.click(screen.getByText('Create channel'));

            await waitFor(() => {
                expect(createChannel).toHaveBeenCalledWith(
                    expect.objectContaining({type: 'P', discoverable: true}),
                    '',
                );
            });
        });

        test('unchecked toggle omits discoverable from payload', async () => {
            (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({data: {id: 'new_channel_id'}}));

            renderWithContext(<NewChannelModal/>, stateWithDiscoverable);

            await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My channel');
            await userEvent.click(screen.getByText('Private Channel'));

            // Don't touch the toggle
            await userEvent.click(screen.getByText('Create channel'));

            await waitFor(() => {
                expect(createChannel).toHaveBeenCalledWith(
                    expect.objectContaining({type: 'P'}),
                    '',
                );
            });
            const calls = (createChannel as jest.Mock).mock.calls;
            const payload = calls[calls.length - 1][0];
            expect(payload).not.toHaveProperty('discoverable');
        });
    });
});

describe('components/new_channel_modal - channel creation', () => {
    const baseState: DeepPartial<GlobalState> = {
        entities: {
            general: {
                config: {
                    UseAnonymousURLs: 'false',
                },
            },
            channels: {
                currentChannelId: 'current_channel_id',
                channels: {
                    current_channel_id: {
                        id: 'current_channel_id',
                        display_name: 'Current channel',
                        name: 'current_channel',
                    },
                },
                roles: {
                    current_channel_id: new Set(['channel_user', 'channel_admin']),
                },
            },
            teams: {
                currentTeamId: 'current_team_id',
                myMembers: {
                    current_team_id: {roles: 'team_user team_admin'},
                },
                teams: {
                    current_team_id: {
                        id: 'current_team_id',
                        description: 'Current team description',
                        name: 'current-team',
                    },
                },
            },
            preferences: {myPreferences: {}},
            users: {
                currentUserId: 'current_user_id',
                profiles: {
                    current_user_id: {roles: 'system_admin system_user'},
                },
            },
            roles: {
                roles: {
                    channel_admin: {permissions: []},
                    channel_user: {permissions: []},
                    team_admin: {permissions: []},
                    team_user: {permissions: [Permissions.CREATE_PRIVATE_CHANNEL]},
                    system_admin: {permissions: [Permissions.CREATE_PUBLIC_CHANNEL]},
                    system_user: {permissions: []},
                },
            },
        },
    };

    const mockChannel: Channel = {
        id: 'new_channel_id',
        create_at: 0,
        update_at: 0,
        delete_at: 0,
        team_id: 'current_team_id',
        type: 'O',
        display_name: 'My Channel',
        name: 'my-channel',
        header: '',
        purpose: '',
        last_post_at: 0,
        last_root_post_at: 0,
        creator_id: '',
        scheme_id: '',
        group_constrained: false,
    };

    beforeEach(() => {
        jest.clearAllMocks();
        mockedUseClassificationMarkings.mockReturnValue({available: false, loading: false, channelField: null, levels: []});
        (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({data: mockChannel, error: null}));
    });

    test('built-in path regression - selecting Private and clicking Create dispatches createChannel', async () => {
        renderWithContext(<NewChannelModal/>, baseState);

        const channelNameInput = screen.getByRole('textbox', {name: 'Channel name'});
        await userEvent.type(channelNameInput, 'My Channel');

        const privateButton = screen.getByText('Private Channel');
        await userEvent.click(privateButton);

        const createButton = screen.getByRole('button', {name: /create channel/i});
        await userEvent.click(createButton);

        await waitFor(() => {
            expect(createChannel).toHaveBeenCalledWith(
                expect.objectContaining({type: 'P', display_name: 'My Channel'}),
                '',
            );
        });
    });
});

describe('components/new_channel_modal - channel attributes', () => {
    const createdChannel: Channel = {
        id: 'new_channel_id',
        create_at: 0,
        update_at: 0,
        delete_at: 0,
        team_id: 'current_team_id',
        type: 'O',
        display_name: 'My Channel',
        name: 'my-channel',
        header: '',
        purpose: '',
        last_post_at: 0,
        last_root_post_at: 0,
        creator_id: '',
        scheme_id: '',
        group_constrained: false,
    };

    const program: PropertyField = {
        id: 'f_program',
        group_id: 'g_access_control',
        name: 'program',
        type: 'select',
        target_id: '',
        target_type: 'system',
        object_type: 'channel',
        permission_values: 'member',

        // Required, because the create dialog now asks only for required
        // attributes — an optional one is added later from Channel Info.
        attrs: {display_name: 'Program', required: true, options: [{id: 'opt_a', name: 'AURORA'}, {id: 'opt_b', name: 'BOREALIS'}]},
        create_at: 1,
        update_at: 1,
        delete_at: 0,
        created_by: '',
        updated_by: '',
    };

    const state: DeepPartial<GlobalState> = {
        entities: {
            general: {config: {UseAnonymousURLs: 'false', FeatureFlagChannelAttributes: 'true', FeatureFlagChannelAttributesRequired: 'true'}},
            channels: {currentChannelId: 'current_channel_id', channels: {}, roles: {}},
            teams: {
                currentTeamId: 'current_team_id',
                myMembers: {current_team_id: {roles: 'team_user'}},
                teams: {current_team_id: {id: 'current_team_id', name: 'current-team'}},
            },
            preferences: {myPreferences: {}},
            users: {currentUserId: 'current_user_id', profiles: {current_user_id: {roles: 'system_admin system_user'}}},
            roles: {
                roles: {
                    team_user: {permissions: []},
                    system_admin: {permissions: [Permissions.CREATE_PUBLIC_CHANNEL]},
                    system_user: {permissions: []},
                },
            },
        },
    };

    beforeEach(() => {
        jest.clearAllMocks();
        mockedUseClassificationMarkings.mockReturnValue({available: false, loading: false, channelField: null, levels: []});
        mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [program]});
        (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({data: createdChannel, error: null}));
        jest.spyOn(Client4, 'patchPropertyValues').mockResolvedValue([]);

        // The picker pages the options endpoint and caches the walk and the
        // option names at module level, so both outlive a single test.
        clearPropertyFieldOptionWalks();
        clearGraphOptionNameCache();
        jest.spyOn(Client4, 'getPropertyFieldOptions').mockResolvedValue({
            options: [{id: 'opt_program', name: 'VALUE_PROGRAM', create_at: 1}],
            has_more: false,
        });
    });

    async function fillAndSelect() {
        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        await userEvent.click(screen.getByText('Select a value'));
        await userEvent.click(screen.getByText('AURORA'));
    }

    test('sends the selected attribute values with the channel it creates', async () => {
        renderWithContext(<NewChannelModal/>, state);

        await fillAndSelect();
        await userEvent.click(screen.getByText('Create channel'));

        // One call, not two: the server needs the values in hand to refuse a
        // channel that would not meet its own requirements.
        await waitFor(() => expect(createChannel).toHaveBeenCalledTimes(1));
        expect((createChannel as jest.Mock).mock.calls[0][0]).toMatchObject({
            property_values: [{field_id: program.id, value: 'opt_a'}],
        });
        expect(Client4.patchPropertyValues).not.toHaveBeenCalled();
    });

    test('blocks creation while a required attribute is empty', async () => {
        renderWithContext(<NewChannelModal/>, state);

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');

        // The server enforces this too; the dialog does it as well so the user
        // finds out while typing rather than on submit.
        expect(screen.getByText('Create channel').closest('button')).toBeDisabled();

        await userEvent.click(screen.getByText('Create channel'));
        expect(createChannel).not.toHaveBeenCalled();
    });

    test('marks a required attribute in the form', () => {
        renderWithContext(<NewChannelModal/>, state);

        expect(screen.getByTestId('channelAttributeRow-program')).toHaveTextContent('Program*');
    });

    test('does not ask for optional attributes at creation', async () => {
        mockedUseChannelAttributes.mockReturnValue({
            enabled: true,
            loading: false,
            failed: false,
            fields: [{...program, attrs: {...program.attrs, required: false}}],
        });

        renderWithContext(<NewChannelModal/>, state);

        // Reachable from Channel Info instead, so creation stays short.
        expect(screen.queryByTestId('channelAttributeRow-program')).not.toBeInTheDocument();

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        await userEvent.click(screen.getByText('Create channel'));

        await waitFor(() => expect(createChannel).toHaveBeenCalled());
        expect((createChannel as jest.Mock).mock.calls[0][0]).not.toHaveProperty('property_values');
    });

    test('does not offer an optional classification field at channel creation', async () => {
        // Classification is a channel attribute like any other now: the create
        // dialog only asks for required attributes, so an optional classification
        // is added later from Channel Info, same as any other optional attribute.
        const classification = {
            ...program,
            id: 'f_classification',
            name: 'classification',
            attrs: {display_name: 'Classification', options: [{id: 'lvl1', name: 'SECRET'}]},
        };
        mockedUseClassificationMarkings.mockReturnValue({
            available: true,
            loading: false,
            channelField: classification,
            levels: [],
        });
        mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [classification]});

        renderWithContext(<NewChannelModal/>, state);

        expect(screen.queryByTestId('channelAttributeRow-classification')).not.toBeInTheDocument();

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        expect(screen.getByText('Create channel').closest('button')).toBeEnabled();

        await userEvent.click(screen.getByText('Create channel'));
        await waitFor(() => expect(createChannel).toHaveBeenCalled());
    });

    test('surfaces a server refusal instead of closing', async () => {
        (createChannel as jest.Mock).mockReturnValue(() => Promise.resolve({
            data: null,
            error: {message: 'This channel is missing required attributes.'},
        }));

        renderWithContext(<NewChannelModal/>, state);

        await fillAndSelect();
        await userEvent.click(screen.getByText('Create channel'));

        await waitFor(() => expect(screen.getByText('This channel is missing required attributes.')).toBeInTheDocument());
    });

    test('hides required attributes and never blocks Create when ChannelAttributesRequired is off', async () => {
        const stateWithRequiredEnforcementOff: DeepPartial<GlobalState> = {
            ...state,
            entities: {
                ...state.entities,
                general: {config: {...state.entities?.general?.config, FeatureFlagChannelAttributesRequired: 'false'}},
            },
        };

        renderWithContext(<NewChannelModal/>, stateWithRequiredEnforcementOff);

        expect(screen.queryByTestId('channelAttributeRow-program')).not.toBeInTheDocument();

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        expect(screen.getByText('Create channel').closest('button')).toBeEnabled();

        await userEvent.click(screen.getByText('Create channel'));
        await waitFor(() => expect(createChannel).toHaveBeenCalled());
        expect((createChannel as jest.Mock).mock.calls[0][0]).not.toHaveProperty('property_values');
    });

    test('still offers a required classification field, without the required marker, when ChannelAttributesRequired is off', async () => {
        // Classification is the one courtesy exception: the System Console hides
        // the Required toggle for channel fields when ChannelAttributesRequired is off,
        // so there is no admin path to freshly require anything during that window.
        // Classification keeps showing anyway (unconditionally), just without the
        // required marker and without blocking Create, since nothing enforces it.
        const classification = {
            ...program,
            id: 'f_classification',
            name: 'classification',
            attrs: {display_name: 'Classification', required: true, options: [{id: 'lvl1', name: 'SECRET'}]},
        };
        mockedUseClassificationMarkings.mockReturnValue({
            available: true,
            loading: false,
            channelField: classification,
            levels: [],
        });
        mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [classification, program]});

        const stateWithRequiredEnforcementOff: DeepPartial<GlobalState> = {
            ...state,
            entities: {
                ...state.entities,
                general: {config: {...state.entities?.general?.config, FeatureFlagChannelAttributesRequired: 'false'}},
            },
        };

        renderWithContext(<NewChannelModal/>, stateWithRequiredEnforcementOff);

        const row = screen.getByTestId('channelAttributeRow-classification');
        expect(row).toBeInTheDocument();
        expect(row).not.toHaveTextContent('Classification*');
        expect(screen.queryByTestId('channelAttributeRow-program')).not.toBeInTheDocument();

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        expect(screen.getByText('Create channel').closest('button')).toBeEnabled();

        await userEvent.click(screen.getByText('Create channel'));
        await waitFor(() => expect(createChannel).toHaveBeenCalled());
    });

    test('does not offer classification when ChannelAttributesRequired is off but classification markings are not enabled', async () => {
        // classification.available false (the "Enable classification markings"
        // radio in the Classification Markings page is off / not configured) means
        // there is no classification field to special-case in the first place.
        mockedUseClassificationMarkings.mockReturnValue({available: false, loading: false, channelField: null, levels: []});
        mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [program]});

        const stateWithRequiredEnforcementOff: DeepPartial<GlobalState> = {
            ...state,
            entities: {
                ...state.entities,
                general: {config: {...state.entities?.general?.config, FeatureFlagChannelAttributesRequired: 'false'}},
            },
        };

        renderWithContext(<NewChannelModal/>, stateWithRequiredEnforcementOff);

        expect(screen.queryByTestId('channelAttributeRow-classification')).not.toBeInTheDocument();
        expect(screen.queryByTestId('channelAttributeRow-program')).not.toBeInTheDocument();
    });

    test('does not offer classification unconditionally when ChannelAttributes itself is off, even with ChannelAttributesRequired off', async () => {
        // The exception is scoped to channelAttributes.enabled specifically —
        // if the umbrella feature itself is off, useChannelAttributes never
        // surfaces the classification field here at all, so nothing to special-case.
        mockedUseClassificationMarkings.mockReturnValue({available: true, loading: false, channelField: null, levels: []});
        mockedUseChannelAttributes.mockReturnValue({enabled: false, loading: false, failed: false, fields: []});

        const stateWithRequiredEnforcementOff: DeepPartial<GlobalState> = {
            ...state,
            entities: {
                ...state.entities,
                general: {config: {...state.entities?.general?.config, FeatureFlagChannelAttributesRequired: 'false'}},
            },
        };

        renderWithContext(<NewChannelModal/>, stateWithRequiredEnforcementOff);

        expect(screen.queryByTestId('channelAttributeRow-classification')).not.toBeInTheDocument();
    });

    test('a required classification field behaves like any other required field when enforcement is on', async () => {
        // With enforcement on (ChannelAttributesRequired = true), classification
        // gets no special treatment: required + enforced blocks Create like any other field.
        const classification = {
            ...program,
            id: 'f_classification',
            name: 'classification',
            attrs: {display_name: 'Classification', required: true, options: [{id: 'lvl1', name: 'SECRET'}]},
        };
        mockedUseClassificationMarkings.mockReturnValue({
            available: true,
            loading: false,
            channelField: classification,
            levels: [],
        });
        mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [classification]});

        renderWithContext(<NewChannelModal/>, state);

        const row = screen.getByTestId('channelAttributeRow-classification');
        expect(row).toHaveTextContent('Classification*');

        await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
        expect(screen.getByText('Create channel').closest('button')).toBeDisabled();
    });

    describe('graph attributes', () => {
        const graphProgram: PropertyField = {
            ...program,
            type: 'graph',
        };

        beforeEach(() => {
            mockedUseChannelAttributes.mockReturnValue({enabled: true, loading: false, failed: false, fields: [graphProgram]});
        });

        test('offers a required graph attribute at creation', () => {
            renderWithContext(<NewChannelModal/>, state);

            expect(screen.getByTestId('channelAttributeRow-program')).toBeInTheDocument();
        });

        test('blocks creation while a required graph attribute has no value', async () => {
            renderWithContext(<NewChannelModal/>, state);

            await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
            expect(screen.getByText('Create channel').closest('button')).toBeDisabled();

            await userEvent.click(screen.getByText('Create channel'));
            expect(createChannel).not.toHaveBeenCalled();
        });

        test('sends the picked graph option ids with the channel it creates', async () => {
            renderWithContext(<NewChannelModal/>, state);

            await userEvent.type(screen.getByPlaceholderText('Enter a name for your new channel'), 'My Channel');
            await userEvent.click(screen.getByTestId('channelAttribute-program'));
            await userEvent.click(await screen.findByRole('menuitemcheckbox', {name: 'VALUE_PROGRAM'}));
            await userEvent.click(screen.getByText('Create channel'));

            await waitFor(() => expect(createChannel).toHaveBeenCalledTimes(1));
            expect((createChannel as jest.Mock).mock.calls[0][0]).toMatchObject({
                property_values: [{field_id: graphProgram.id, value: ['opt_program']}],
            });
        });
    });
});
