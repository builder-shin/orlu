// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import {defineMessage} from 'react-intl';

import type {ChannelNotifyProps} from '@mattermost/types/channels';
import type {UserNotifyProps} from '@mattermost/types/users';

import type {SelectOption} from 'components/widgets/modals/components/react_select_item';

import bing from 'sounds/bing.mp3';
import crackle from 'sounds/crackle.mp3';
import down from 'sounds/down.mp3';
import hello from 'sounds/hello.mp3';
import ripple from 'sounds/ripple.mp3';
import upstairs from 'sounds/upstairs.mp3';
import {DesktopSound} from 'utils/constants';

export const DesktopNotificationSounds = {
    DEFAULT: 'default',
    BING: 'Bing',
    CRACKLE: 'Crackle',
    DOWN: 'Down',
    HELLO: 'Hello',
    RIPPLE: 'Ripple',
    UPSTAIRS: 'Upstairs',
} as const;

export const notificationSounds = new Map<string, string>([
    [DesktopNotificationSounds.BING, bing],
    [DesktopNotificationSounds.CRACKLE, crackle],
    [DesktopNotificationSounds.DOWN, down],
    [DesktopNotificationSounds.HELLO, hello],
    [DesktopNotificationSounds.RIPPLE, ripple],
    [DesktopNotificationSounds.UPSTAIRS, upstairs],
]);

export const notificationSoundKeys = Array.from(notificationSounds.keys());

export const optionsOfMessageNotificationSoundsSelect: SelectOption[] = notificationSoundKeys.map((soundName) => {
    if (soundName === DesktopNotificationSounds.BING) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundBing',
                defaultMessage: 'Bing',
            }),
        };
    } else if (soundName === DesktopNotificationSounds.CRACKLE) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundCrackle',
                defaultMessage: 'Crackle',
            }),
        };
    } else if (soundName === DesktopNotificationSounds.DOWN) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundDown',
                defaultMessage: 'Down',
            }),
        };
    } else if (soundName === DesktopNotificationSounds.HELLO) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundHello',
                defaultMessage: 'Hello',
            }),
        };
    } else if (soundName === DesktopNotificationSounds.RIPPLE) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundRipple',
                defaultMessage: 'Ripple',
            }),
        };
    } else if (soundName === DesktopNotificationSounds.UPSTAIRS) {
        return {
            value: soundName,
            label: defineMessage({
                id: 'user.settings.notifications.desktopNotificationSound.soundUpstairs',
                defaultMessage: 'Upstairs',
            }),
        };
    }
    return {
        value: '',
        label: '',
    };
});

export function getValueOfNotificationSoundsSelect(soundName?: string) {
    const soundOption = optionsOfMessageNotificationSoundsSelect.find((option) => option.value === soundName);

    if (!soundOption) {
        return undefined;
    }

    return soundOption;
}

let canDing = true;
export function ding(name: string) {
    if (canDing) {
        tryNotificationSound(name);
        canDing = false;
        setTimeout(() => {
            canDing = true;
        }, 3000);
    }
}

export function tryNotificationSound(name: string) {
    const audio = new Audio(notificationSounds.get(name) ?? notificationSounds.get('Bing'));
    audio.play();
}

/**
 * This conversion is needed because User's preference for desktop sound is stored as either true or false. On the other hand,
 * Channel's specific desktop sound is stored as either On or Off.
 */
export function convertDesktopSoundNotifyPropFromUserToDesktop(userNotifyDesktopSound?: UserNotifyProps['desktop_sound']): ChannelNotifyProps['desktop_sound'] {
    if (userNotifyDesktopSound && userNotifyDesktopSound === 'false') {
        return DesktopSound.OFF;
    }

    return DesktopSound.ON;
}
