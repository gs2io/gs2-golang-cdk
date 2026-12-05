package exchange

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

type RateModelTimingType string

const RateModelTimingTypeImmediate = RateModelTimingType("immediate")
const RateModelTimingTypeAwait = RateModelTimingType("await")

func (p RateModelTimingType) Pointer() *RateModelTimingType {
	return &p
}

type RateModelCancelMode string

const RateModelCancelModeDisabled = RateModelCancelMode("disabled")
const RateModelCancelModeFixed = RateModelCancelMode("fixed")
const RateModelCancelModeRevert = RateModelCancelMode("revert")

func (p RateModelCancelMode) Pointer() *RateModelCancelMode {
	return &p
}

type RateModel struct {
	Name                 string
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	TimingType           RateModelTimingType
	LockTime             *int32
	AcquireActions       []AcquireAction
	CancelMode           *RateModelCancelMode
	CancelAcquireActions []AcquireAction
}

type RateModelOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	LockTime             *int32
	AcquireActions       []AcquireAction
	CancelMode           *RateModelCancelMode
	CancelAcquireActions []AcquireAction
}

func NewRateModel(
	name string,
	timingType RateModelTimingType,
	options RateModelOptions,
) RateModel {
	_data := RateModel{
		Name:                 name,
		TimingType:           timingType,
		Metadata:             options.Metadata,
		VerifyActions:        options.VerifyActions,
		ConsumeActions:       options.ConsumeActions,
		LockTime:             options.LockTime,
		AcquireActions:       options.AcquireActions,
		CancelMode:           options.CancelMode,
		CancelAcquireActions: options.CancelAcquireActions,
	}
	return _data
}

type RateModelTimingTypeIsImmediateOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	AcquireActions       []AcquireAction
	CancelAcquireActions []AcquireAction
}

func NewRateModelTimingTypeIsImmediate(
	name string,
	options RateModelTimingTypeIsImmediateOptions,
) RateModel {
	return NewRateModel(
		name,
		RateModelTimingTypeImmediate,
		RateModelOptions{
			Metadata:             options.Metadata,
			VerifyActions:        options.VerifyActions,
			ConsumeActions:       options.ConsumeActions,
			AcquireActions:       options.AcquireActions,
			CancelAcquireActions: options.CancelAcquireActions,
		},
	)
}

type RateModelTimingTypeIsAwaitOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	AcquireActions       []AcquireAction
	CancelAcquireActions []AcquireAction
}

func NewRateModelTimingTypeIsAwait(
	name string,
	lockTime int32,
	cancelMode RateModelCancelMode,
	options RateModelTimingTypeIsAwaitOptions,
) RateModel {
	return NewRateModel(
		name,
		RateModelTimingTypeAwait,
		RateModelOptions{
			Metadata:             options.Metadata,
			VerifyActions:        options.VerifyActions,
			ConsumeActions:       options.ConsumeActions,
			LockTime:             &lockTime,
			AcquireActions:       options.AcquireActions,
			CancelMode:           &cancelMode,
			CancelAcquireActions: options.CancelAcquireActions,
		},
	)
}

type RateModelCancelModeIsDisabledOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	AcquireActions       []AcquireAction
	CancelAcquireActions []AcquireAction
}

func NewRateModelCancelModeIsDisabled(
	name string,
	timingType RateModelTimingType,
	options RateModelCancelModeIsDisabledOptions,
) RateModel {
	return NewRateModel(
		name,
		timingType,
		RateModelOptions{
			Metadata:       options.Metadata,
			VerifyActions:  options.VerifyActions,
			ConsumeActions: options.ConsumeActions,
			AcquireActions: options.AcquireActions,
			CancelMode: func() *RateModelCancelMode {
				v := RateModelCancelModeDisabled
				return &v
			}(),
			CancelAcquireActions: options.CancelAcquireActions,
		},
	)
}

type RateModelCancelModeIsFixedOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	AcquireActions       []AcquireAction
	CancelAcquireActions []AcquireAction
}

func NewRateModelCancelModeIsFixed(
	name string,
	timingType RateModelTimingType,
	options RateModelCancelModeIsFixedOptions,
) RateModel {
	return NewRateModel(
		name,
		timingType,
		RateModelOptions{
			Metadata:       options.Metadata,
			VerifyActions:  options.VerifyActions,
			ConsumeActions: options.ConsumeActions,
			AcquireActions: options.AcquireActions,
			CancelMode: func() *RateModelCancelMode {
				v := RateModelCancelModeFixed
				return &v
			}(),
			CancelAcquireActions: options.CancelAcquireActions,
		},
	)
}

type RateModelCancelModeIsRevertOptions struct {
	Metadata             *string
	VerifyActions        []VerifyAction
	ConsumeActions       []ConsumeAction
	AcquireActions       []AcquireAction
	CancelAcquireActions []AcquireAction
}

func NewRateModelCancelModeIsRevert(
	name string,
	timingType RateModelTimingType,
	options RateModelCancelModeIsRevertOptions,
) RateModel {
	return NewRateModel(
		name,
		timingType,
		RateModelOptions{
			Metadata:       options.Metadata,
			VerifyActions:  options.VerifyActions,
			ConsumeActions: options.ConsumeActions,
			AcquireActions: options.AcquireActions,
			CancelMode: func() *RateModelCancelMode {
				v := RateModelCancelModeRevert
				return &v
			}(),
			CancelAcquireActions: options.CancelAcquireActions,
		},
	)
}

func (p *RateModel) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Name"] = p.Name
	if p.Metadata != nil {
		properties["Metadata"] = p.Metadata
	}
	{
		values := make([]map[string]interface{}, len(p.VerifyActions))
		for i, element := range p.VerifyActions {
			values[i] = element.Properties()
		}
		properties["VerifyActions"] = values
	}
	{
		values := make([]map[string]interface{}, len(p.ConsumeActions))
		for i, element := range p.ConsumeActions {
			values[i] = element.Properties()
		}
		properties["ConsumeActions"] = values
	}
	properties["TimingType"] = p.TimingType
	if p.LockTime != nil {
		properties["LockTime"] = p.LockTime
	}
	{
		values := make([]map[string]interface{}, len(p.AcquireActions))
		for i, element := range p.AcquireActions {
			values[i] = element.Properties()
		}
		properties["AcquireActions"] = values
	}
	if p.CancelMode != nil {
		properties["CancelMode"] = p.CancelMode
	}
	{
		values := make([]map[string]interface{}, len(p.CancelAcquireActions))
		for i, element := range p.CancelAcquireActions {
			values[i] = element.Properties()
		}
		properties["CancelAcquireActions"] = values
	}
	return properties
}
