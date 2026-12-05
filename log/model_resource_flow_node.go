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

type ResourceFlowNodeKind string

const ResourceFlowNodeKindPivot = ResourceFlowNodeKind("pivot")
const ResourceFlowNodeKindResource = ResourceFlowNodeKind("resource")
const ResourceFlowNodeKindProcess = ResourceFlowNodeKind("process")
const ResourceFlowNodeKindResourceGroup = ResourceFlowNodeKind("resourceGroup")
const ResourceFlowNodeKindProcessGroup = ResourceFlowNodeKind("processGroup")
const ResourceFlowNodeKindOther = ResourceFlowNodeKind("other")
const ResourceFlowNodeKindNothing = ResourceFlowNodeKind("nothing")
const ResourceFlowNodeKindBalance = ResourceFlowNodeKind("balance")
const ResourceFlowNodeKindContext = ResourceFlowNodeKind("context")
const ResourceFlowNodeKindContextGroup = ResourceFlowNodeKind("contextGroup")

func (p ResourceFlowNodeKind) Pointer() *ResourceFlowNodeKind {
	return &p
}

type ResourceFlowNode struct {
	Column int32
	Kind   ResourceFlowNodeKind
	Key    *string
}

type ResourceFlowNodeOptions struct {
	Key *string
}

func NewResourceFlowNode(
	column int32,
	kind ResourceFlowNodeKind,
	options ResourceFlowNodeOptions,
) ResourceFlowNode {
	_data := ResourceFlowNode{
		Column: column,
		Kind:   kind,
		Key:    options.Key,
	}
	return _data
}

func (p *ResourceFlowNode) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Column"] = p.Column
	properties["Kind"] = p.Kind
	if p.Key != nil {
		properties["Key"] = p.Key
	}
	return properties
}
