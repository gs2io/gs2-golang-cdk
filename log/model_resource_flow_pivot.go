package log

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

type ResourceFlowPivotPivotType string

const ResourceFlowPivotPivotTypeResource = ResourceFlowPivotPivotType("resource")
const ResourceFlowPivotPivotTypeProcess = ResourceFlowPivotPivotType("process")

func (p ResourceFlowPivotPivotType) Pointer() *ResourceFlowPivotPivotType {
	return &p
}

type ResourceFlowPivot struct {
	PivotType ResourceFlowPivotPivotType
	Key       string
	Units     int64
}

type ResourceFlowPivotOptions struct {
}

func NewResourceFlowPivot(
	pivotType ResourceFlowPivotPivotType,
	key string,
	units int64,
	options ResourceFlowPivotOptions,
) ResourceFlowPivot {
	_data := ResourceFlowPivot{
		PivotType: pivotType,
		Key:       key,
		Units:     units,
	}
	return _data
}

func (p *ResourceFlowPivot) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["PivotType"] = p.PivotType
	properties["Key"] = p.Key
	properties["Units"] = p.Units
	return properties
}
