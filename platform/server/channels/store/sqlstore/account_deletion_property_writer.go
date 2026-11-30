// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"encoding/json"
	"slices"

	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func propertyActorIDs(created, updated string) []string {
	var ids []string
	for _, id := range []string{created, updated} {
		if id != "" && id != model.CallerIDLocalAdmin {
			ids = append(ids, id)
		}
	}
	return ids
}

type propertyWriteType struct {
	ID   string
	Type model.PropertyFieldType
}

func propertyWriteTypes(tx *sqlxTxWrapper, fieldIDs []string, lock string) ([]propertyWriteType, error) {
	var kinds []propertyWriteType
	err := tx.Select(&kinds, "SELECT id,coalesce(type::text,'') AS type FROM propertyfields WHERE id=ANY($1) ORDER BY id "+lock, pq.Array(fieldIDs))
	return kinds, err
}

// Only user and multiuser fields encode user IDs. All other values remain
// opaque, including free text that happens to equal a user ID.
func propertyUserValueIDs(kind model.PropertyFieldType, raw json.RawMessage) ([]string, error) {
	var ids []string
	switch kind {
	case model.PropertyFieldTypeUser:
		var id string
		if err := json.Unmarshal(raw, &id); err != nil {
			return nil, err
		}
		if id != "" {
			ids = append(ids, id)
		}
	case model.PropertyFieldTypeMultiuser:
		if err := json.Unmarshal(raw, &ids); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

func lockPropertyValueWriters(tx *sqlxTxWrapper, values []*model.PropertyValue) error {
	fields := make([]string, 0, len(values))
	for _, v := range values {
		fields = append(fields, v.FieldID)
	}
	before, err := propertyWriteTypes(tx, fields, "")
	if err != nil {
		return err
	}
	types := make(map[string]model.PropertyFieldType, len(before))
	for _, f := range before {
		types[f.ID] = f.Type
	}
	var owners []string
	for _, v := range values {
		owners = append(owners, propertyActorIDs(v.CreatedBy, v.UpdatedBy)...)
		if v.TargetType == model.PropertyValueTargetTypeUser {
			owners = append(owners, v.TargetID)
		}
		references, err := propertyUserValueIDs(types[v.FieldID], v.Value)
		if err != nil {
			return err
		}
		owners = append(owners, references...)
	}
	if err := tx.lockWriteOwners(owners...); err != nil {
		return err
	}
	var targets []string
	for _, v := range values {
		if v.TargetType == model.PropertyValueTargetTypePost {
			targets = append(targets, v.TargetID)
		}
	}
	if err := lockLivePostTargets(tx, targets); err != nil {
		return err
	}
	after, err := propertyWriteTypes(tx, fields, "FOR SHARE")
	if err != nil {
		return err
	}
	if !slices.Equal(before, after) {
		return store.NewErrConflict("PropertyField", nil, "field type changed")
	}
	return nil
}

func lockPropertyFieldWriters(tx *sqlxTxWrapper, fields []*model.PropertyField, existing bool) error {
	var owners, ids []string
	next := make(map[string]model.PropertyFieldType, len(fields))
	for _, f := range fields {
		ids = append(ids, f.ID)
		owners = append(owners, propertyActorIDs(f.CreatedBy, f.UpdatedBy)...)
		if f.TargetType == model.PropertyValueTargetTypeUser && f.TargetID != "" {
			owners = append(owners, f.TargetID)
		}
		for _, o := range model.GetPropertyFieldOwners(f) {
			if o.Type == model.PropertyOwnerTypeUser {
				owners = append(owners, o.ID)
			}
		}
		next[f.ID] = f.Type
	}
	if !existing {
		return tx.lockWriteOwners(owners...)
	}
	before, err := propertyWriteTypes(tx, ids, "")
	if err != nil {
		return err
	}
	// Changing a field to a user type changes the meaning of existing
	// values. Inspect only that field's newly typed values.
	readConvertedIDs := func() ([]string, error) {
		var result []string
		for _, f := range before {
			kind := next[f.ID]
			if f.Type == kind || (kind != model.PropertyFieldTypeUser && kind != model.PropertyFieldTypeMultiuser) {
				continue
			}
			var rawValues [][]byte
			if err := tx.Select(&rawValues, "SELECT DISTINCT value FROM propertyvalues WHERE fieldid=$1", f.ID); err != nil {
				return nil, err
			}
			for _, raw := range rawValues {
				v, err := propertyUserValueIDs(kind, raw)
				if err != nil {
					return nil, err
				}
				result = append(result, v...)
			}
		}
		slices.Sort(result)
		return slices.Compact(result), nil
	}
	converted, err := readConvertedIDs()
	if err != nil {
		return err
	}
	if err := tx.lockWriteOwners(append(owners, converted...)...); err != nil {
		return err
	}
	after, err := propertyWriteTypes(tx, ids, "FOR UPDATE")
	if err != nil {
		return err
	}
	if !slices.Equal(before, after) {
		return store.NewErrConflict("PropertyField", nil, "field type changed")
	}
	current, err := readConvertedIDs()
	if err != nil {
		return err
	}
	if !slices.Equal(converted, current) {
		return store.NewErrConflict("PropertyField", nil, "field values changed")
	}
	return nil
}
