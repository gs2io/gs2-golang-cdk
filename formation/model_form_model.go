package formation

/*
Copyright 2016 Game Server Services, Inc. or its affiliates. All Rights
Reserved.

Licensed under the Apache License, Version 2.0 (the "License").
You may not use this file except in compliance with the License.
A copy of the License is located at

 http://www.apache.org/licenses/LICENSE-2.0

or in the "license" file accompanying this file. This file is distributed
on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
express or implied. See the License for the specific language governing
permissions and limitations under the License.
*/

import (
	. "github.com/gs2io/gs2-golang-cdk/core"
)

var _ = AcquireAction{}

type FormModelEnableUniquePropertyId string

const FormModelEnableUniquePropertyIdEnable = FormModelEnableUniquePropertyId("enable")
const FormModelEnableUniquePropertyIdDisable = FormModelEnableUniquePropertyId("disable")

func (p FormModelEnableUniquePropertyId) Pointer() *FormModelEnableUniquePropertyId {
	return &p
}

type FormModel struct {
	Name                   string
	Metadata               *string
	Slots                  []SlotModel
	EnableUniquePropertyId FormModelEnableUniquePropertyId
	UniquePropertyIdRegex  *string
}

type FormModelOptions struct {
	Metadata              *string
	UniquePropertyIdRegex *string
}

func NewFormModel(
	name string,
	slots []SlotModel,
	enableUniquePropertyId FormModelEnableUniquePropertyId,
	options FormModelOptions,
) FormModel {
	_data := FormModel{
		Name:                   name,
		Slots:                  slots,
		EnableUniquePropertyId: enableUniquePropertyId,
		Metadata:               options.Metadata,
		UniquePropertyIdRegex:  options.UniquePropertyIdRegex,
	}
	return _data
}

type FormModelEnableUniquePropertyIdIsEnableOptions struct {
	Metadata              *string
	UniquePropertyIdRegex *string
}

func NewFormModelEnableUniquePropertyIdIsEnable(
	name string,
	slots []SlotModel,
	options FormModelEnableUniquePropertyIdIsEnableOptions,
) FormModel {
	return NewFormModel(
		name,
		slots,
		FormModelEnableUniquePropertyIdEnable,
		FormModelOptions{
			Metadata:              options.Metadata,
			UniquePropertyIdRegex: options.UniquePropertyIdRegex,
		},
	)
}

type FormModelEnableUniquePropertyIdIsDisableOptions struct {
	Metadata              *string
	UniquePropertyIdRegex *string
}

func NewFormModelEnableUniquePropertyIdIsDisable(
	name string,
	slots []SlotModel,
	options FormModelEnableUniquePropertyIdIsDisableOptions,
) FormModel {
	return NewFormModel(
		name,
		slots,
		FormModelEnableUniquePropertyIdDisable,
		FormModelOptions{
			Metadata:              options.Metadata,
			UniquePropertyIdRegex: options.UniquePropertyIdRegex,
		},
	)
}

func (p *FormModel) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Name"] = p.Name
	if p.Metadata != nil {
		properties["Metadata"] = p.Metadata
	}
	{
		values := make([]map[string]interface{}, len(p.Slots))
		for i, element := range p.Slots {
			values[i] = element.Properties()
		}
		properties["Slots"] = values
	}
	properties["EnableUniquePropertyId"] = p.EnableUniquePropertyId
	if p.UniquePropertyIdRegex != nil {
		properties["UniquePropertyIdRegex"] = p.UniquePropertyIdRegex
	}
	return properties
}
