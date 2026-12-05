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

type ResourceFlowLink struct {
	Source int32
	Target int32
	Value  float64
	Units  int64
	Amount *float64
}

type ResourceFlowLinkOptions struct {
	Amount *float64
}

func NewResourceFlowLink(
	source int32,
	target int32,
	value float64,
	units int64,
	options ResourceFlowLinkOptions,
) ResourceFlowLink {
	_data := ResourceFlowLink{
		Source: source,
		Target: target,
		Value:  value,
		Units:  units,
		Amount: options.Amount,
	}
	return _data
}

func (p *ResourceFlowLink) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Source"] = p.Source
	properties["Target"] = p.Target
	properties["Value"] = p.Value
	properties["Units"] = p.Units
	if p.Amount != nil {
		properties["Amount"] = p.Amount
	}
	return properties
}
