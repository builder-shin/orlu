// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

import type {IntlShape} from 'react-intl';

import * as limits from './limits';
import * as mmBlock from './orlu_block';
import {
    ADAPTIVE_CARDS_COMPLEX,
    ADAPTIVE_CARDS_SIMPLE,
    ATTACHMENTS_COMPLEX,
    ATTACHMENTS_SIMPLE,
    BLOCK_KIT_COMPLEX,
    BLOCK_KIT_SIMPLE,
    MALFORMED_ADAPTIVE_CARDS,
    MALFORMED_ATTACHMENTS,
    MALFORMED_BLOCK_KIT,
    MALFORMED_MM_BLOCKS_MIXED,
    MALFORMED_MM_BLOCKS_ONLY_INVALID,
    MM_BLOCKS_COMPLEX,
    MM_BLOCKS_SIMPLE,
} from './test_fixtures';

import {getPostInteractiveIntegrationFormat, hasInteractiveMessageProps, translatePostProps} from './index';

const mockIntl = {
    formatMessage: jest.fn((descriptor) => descriptor.defaultMessage),
} as unknown as IntlShape;

describe('hasInteractiveMessageProps', () => {
    it('should return false for missing or empty interactive props', () => {
        expect(hasInteractiveMessageProps(undefined)).toBe(false);
        expect(hasInteractiveMessageProps({})).toBe(false);
        expect(hasInteractiveMessageProps({
            orlu_blocks: [],
            blocks: [],
            cards: [],
            attachments: [],
        })).toBe(false);
    });

    it('should return true when any supported interactive array is non-empty', () => {
        expect(hasInteractiveMessageProps({orlu_blocks: MM_BLOCKS_SIMPLE})).toBe(true);
        expect(hasInteractiveMessageProps({blocks: BLOCK_KIT_SIMPLE})).toBe(true);
        expect(hasInteractiveMessageProps({cards: ADAPTIVE_CARDS_SIMPLE})).toBe(true);
        expect(hasInteractiveMessageProps({attachments: ATTACHMENTS_SIMPLE})).toBe(true);
    });
});

describe('translatePostProps', () => {
    describe('empty and missing content', () => {
        it('should return null when props have no interactive content', () => {
            expect(translatePostProps({}, mockIntl)).toBeNull();
            expect(translatePostProps({message: 'plain post'}, mockIntl)).toBeNull();
        });

        it('should return null when interactive arrays are empty', () => {
            expect(translatePostProps({
                orlu_blocks: [],
                blocks: [],
                cards: [],
                attachments: [],
            }, mockIntl)).toBeNull();
        });
    });

    describe('format priority', () => {
        it('should prefer orlu_blocks over blocks, cards, and attachments', () => {
            expect(translatePostProps({
                orlu_blocks: [...MM_BLOCKS_SIMPLE],
                blocks: [...BLOCK_KIT_SIMPLE],
                cards: [...ADAPTIVE_CARDS_SIMPLE],
                attachments: [...ATTACHMENTS_SIMPLE],
            }, mockIntl)).toMatchSnapshot();
        });

        it('should prefer blocks over cards and attachments when orlu_blocks is absent', () => {
            expect(translatePostProps({
                blocks: [...BLOCK_KIT_SIMPLE],
                cards: [...ADAPTIVE_CARDS_SIMPLE],
                attachments: [...ATTACHMENTS_SIMPLE],
            }, mockIntl)).toMatchSnapshot();
        });

        it('should prefer cards over attachments when orlu_blocks and blocks are absent', () => {
            expect(translatePostProps({
                cards: [...ADAPTIVE_CARDS_SIMPLE],
                attachments: [...ATTACHMENTS_SIMPLE],
            }, mockIntl)).toMatchSnapshot();
        });
    });

    describe('simple payloads', () => {
        it('should translate native orlu_blocks', () => {
            expect(translatePostProps({orlu_blocks: [...MM_BLOCKS_SIMPLE]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate Block Kit blocks', () => {
            expect(translatePostProps({blocks: [...BLOCK_KIT_SIMPLE]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate Adaptive Cards', () => {
            expect(translatePostProps({cards: [...ADAPTIVE_CARDS_SIMPLE]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate legacy attachments', () => {
            expect(translatePostProps({attachments: [...ATTACHMENTS_SIMPLE]}, mockIntl)).toMatchSnapshot();
        });
    });

    describe('complex payloads', () => {
        it('should translate rich orlu_blocks (container, column_set, collapsible, select)', () => {
            expect(translatePostProps({orlu_blocks: [...MM_BLOCKS_COMPLEX]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate rich attachments (fields, media, footer, actions, multiple cards)', () => {
            expect(translatePostProps({attachments: [...ATTACHMENTS_COMPLEX]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate rich Block Kit (accessory, fields, image, select)', () => {
            expect(translatePostProps({blocks: [...BLOCK_KIT_COMPLEX]}, mockIntl)).toMatchSnapshot();
        });

        it('should translate rich Adaptive Cards (columns, image, action set)', () => {
            expect(translatePostProps({cards: [...ADAPTIVE_CARDS_COMPLEX]}, mockIntl)).toMatchSnapshot();
        });
    });

    describe('attachment fields', () => {
        const fieldsContainerOf = (fields: unknown[]) => {
            const result = translatePostProps({attachments: [{fields}]}, mockIntl);
            return result?.[0].type === 'container' ? result[0].content[0] : undefined;
        };

        it('should render titles of fields with empty values', () => {
            expect(fieldsContainerOf([
                {title: 'Great (1 vote)', value: '', short: true},
                {title: 'Meh (0 votes)', value: '', short: true},
            ])).toEqual({
                type: 'container',
                flow: 'vertical',
                gap: 'medium',
                content: [{
                    type: 'column_set',
                    columns: [
                        {type: 'column', width: 'stretch', gap: 'none', items: [{type: 'text', text: '**Great (1 vote):**'}]},
                        {type: 'column', width: 'stretch', gap: 'none', items: [{type: 'text', text: '**Meh (0 votes):**'}]},
                    ],
                }],
            });
        });

        it('should render a titled field with a null value alongside fields that have values', () => {
            expect(fieldsContainerOf([
                {title: 'Monday', value: '@alice, @bob'},
                {title: 'Friday', value: null},
            ])).toEqual({
                type: 'container',
                flow: 'vertical',
                gap: 'medium',
                content: [
                    {type: 'container', flow: 'vertical', gap: 'none', content: [{type: 'text', text: '**Monday:**'}, {type: 'text', text: '@alice, @bob'}]},
                    {type: 'container', flow: 'vertical', gap: 'none', content: [{type: 'text', text: '**Friday:**'}]},
                ],
            });
        });

        it('should skip fields with neither a title nor a value', () => {
            expect(fieldsContainerOf([
                {title: '', value: ''},
                {title: ' ', value: null},
                {value: 'kept'},
            ])).toEqual({
                type: 'container',
                flow: 'vertical',
                gap: 'medium',
                content: [
                    {type: 'container', flow: 'vertical', gap: 'none', content: [{type: 'text', text: 'kept'}]},
                ],
            });
        });

        it('should omit the fields container when every field is empty', () => {
            expect(translatePostProps({attachments: [{fields: [{title: '', value: ''}]}]}, mockIntl)).toEqual([]);
        });
    });

    describe('malformed inputs', () => {
        it('should fall through when orlu_blocks is not an array and use attachments', () => {
            expect(translatePostProps({
                orlu_blocks: 'not-an-array' as unknown,
                attachments: [{text: 'fallback attachment'}],
            }, mockIntl)).toMatchSnapshot();
        });

        it('should not fall through when orlu_blocks is a non-empty array but every entry is invalid', () => {
            const result = translatePostProps({orlu_blocks: [...MALFORMED_MM_BLOCKS_ONLY_INVALID]}, mockIntl);
            expect(result).toEqual([]);
            expect(translatePostProps({
                orlu_blocks: [...MALFORMED_MM_BLOCKS_ONLY_INVALID],
                attachments: [{text: 'ignored because orlu_blocks length > 0'}],
            }, mockIntl)).toEqual([]);
        });

        it('should keep valid orlu_blocks and drop invalid siblings', () => {
            expect(translatePostProps({orlu_blocks: [...MALFORMED_MM_BLOCKS_MIXED]}, mockIntl)).toMatchSnapshot();
        });

        it('should skip invalid attachment entries and keep partial attachment content', () => {
            expect(translatePostProps({attachments: [...MALFORMED_ATTACHMENTS]}, mockIntl)).toMatchSnapshot();
        });

        it('should return empty array when every attachment entry is unusable', () => {
            expect(translatePostProps({attachments: [null, {}, 'x']}, mockIntl)).toEqual([]);
        });

        it('should skip invalid Block Kit blocks and keep valid sections', () => {
            expect(translatePostProps({blocks: [...MALFORMED_BLOCK_KIT]}, mockIntl)).toMatchSnapshot();
        });

        it('should skip non-AdaptiveCard entries and partial invalid card bodies', () => {
            expect(translatePostProps({cards: [...MALFORMED_ADAPTIVE_CARDS]}, mockIntl)).toMatchSnapshot();
        });

        it('should return empty array when cards array has no translatable AdaptiveCard', () => {
            expect(translatePostProps({cards: [null, {type: 'NotACard'}]}, mockIntl)).toEqual([]);
        });

        it('should treat non-array interactive props as absent for format detection', () => {
            expect(translatePostProps({
                orlu_blocks: {type: 'text', text: 'object not array'} as unknown,
                blocks: null as unknown,
                cards: undefined,
                attachments: [{text: 'uses attachments'}],
            }, mockIntl)).toMatchSnapshot();
        });
    });

    describe('translation errors', () => {
        afterEach(() => {
            jest.restoreAllMocks();
        });

        it('should return an error block when orlu_blocks translation throws', () => {
            jest.spyOn(mmBlock, 'translateMMBlocks').mockImplementation(() => {
                throw new RangeError('Maximum call stack size exceeded');
            });
            expect(translatePostProps({orlu_blocks: [{type: 'text', text: 'x'}]}, mockIntl)).toEqual([{
                type: 'container',
                accent_color: 'danger',
                border: true,
                content: [
                    {type: 'text', text: '**This interactive message could not be displayed.**'},
                    {type: 'text', text: 'Maximum call stack size exceeded', is_subtle: true},
                ],
            }]);
        });

        it('should return an error block when applyBlockTranslationLimits throws', () => {
            jest.spyOn(limits, 'applyBlockTranslationLimits').mockImplementation(() => {
                throw new Error('limit walk failed');
            });
            expect(translatePostProps({orlu_blocks: [{type: 'text', text: 'ok'}]}, mockIntl)).toEqual([{
                type: 'container',
                accent_color: 'danger',
                border: true,
                content: [
                    {type: 'text', text: '**This interactive message could not be displayed.**'},
                    {type: 'text', text: 'limit walk failed', is_subtle: true},
                ],
            }]);
        });
    });
});

describe('getPostInteractiveIntegrationFormat', () => {
    it('should return orlu_block when orlu_blocks is non-empty', () => {
        expect(getPostInteractiveIntegrationFormat({orlu_blocks: [...MM_BLOCKS_SIMPLE]})).toBe('orlu_block');
    });

    it('should return block when blocks is non-empty and orlu_blocks is not used', () => {
        expect(getPostInteractiveIntegrationFormat({blocks: [...BLOCK_KIT_SIMPLE]})).toBe('block');
    });

    it('should return card when cards is non-empty and higher-priority formats are absent', () => {
        expect(getPostInteractiveIntegrationFormat({cards: [...ADAPTIVE_CARDS_SIMPLE]})).toBe('card');
    });

    it('should return attachment when only attachments are present', () => {
        expect(getPostInteractiveIntegrationFormat({attachments: [...ATTACHMENTS_SIMPLE]})).toBe('attachment');
    });

    it('should default to attachment when no interactive arrays are present', () => {
        expect(getPostInteractiveIntegrationFormat({})).toBe('attachment');
    });

    it('should match translatePostProps source priority', () => {
        const allFormats = {
            orlu_blocks: [...MM_BLOCKS_SIMPLE],
            blocks: [...BLOCK_KIT_SIMPLE],
            cards: [...ADAPTIVE_CARDS_SIMPLE],
            attachments: [...ATTACHMENTS_SIMPLE],
        };

        expect(getPostInteractiveIntegrationFormat(allFormats)).toBe('orlu_block');
        expect(translatePostProps(allFormats, mockIntl)).not.toBeNull();

        const withoutMmBlocks = {
            blocks: [...BLOCK_KIT_SIMPLE],
            cards: [...ADAPTIVE_CARDS_SIMPLE],
            attachments: [...ATTACHMENTS_SIMPLE],
        };
        expect(getPostInteractiveIntegrationFormat(withoutMmBlocks)).toBe('block');

        const onlyAttachments = {attachments: [...ATTACHMENTS_SIMPLE]};
        expect(getPostInteractiveIntegrationFormat(onlyAttachments)).toBe('attachment');
    });

    describe('malformed inputs', () => {
        it('should ignore non-array orlu_blocks when choosing integration format', () => {
            expect(getPostInteractiveIntegrationFormat({
                orlu_blocks: 'invalid' as unknown,
                blocks: [...BLOCK_KIT_SIMPLE],
            })).toBe('block');
        });

        it('should return orlu_block when orlu_blocks is a non-empty array even if translation yields no blocks', () => {
            expect(getPostInteractiveIntegrationFormat({
                orlu_blocks: [...MALFORMED_MM_BLOCKS_ONLY_INVALID],
            })).toBe('orlu_block');
        });

        it('should return attachment for empty arrays', () => {
            expect(getPostInteractiveIntegrationFormat({
                orlu_blocks: [],
                blocks: [],
                cards: [],
                attachments: [],
            })).toBe('attachment');
        });
    });
});
