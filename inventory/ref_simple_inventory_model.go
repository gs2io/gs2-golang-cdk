package inventory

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

type SimpleInventoryModelRef struct {
	NamespaceName string
	InventoryName string
}

func (p *SimpleInventoryModelRef) SimpleItemModel(
	itemName string,
) *SimpleItemModelRef {
	return &SimpleItemModelRef{
		NamespaceName: p.NamespaceName,
		InventoryName: p.InventoryName,
		ItemName:      itemName,
	}
}

func (p *SimpleInventoryModelRef) AcquireSimpleItems(
	acquireCounts []AcquireCount,
	ignoreBuff *bool,
) AcquireAction {
	return AcquireSimpleItemsByUserId(
		p.NamespaceName,
		p.InventoryName,
		acquireCounts,
		ignoreBuff,
	)
}

func (p *SimpleInventoryModelRef) SetSimpleItems(
	counts []HeldCount,
) AcquireAction {
	return SetSimpleItemsByUserId(
		p.NamespaceName,
		p.InventoryName,
		counts,
	)
}

func (p *SimpleInventoryModelRef) ConsumeSimpleItems(
	consumeCounts []ConsumeCount,
	ignoreBuff *bool,
) ConsumeAction {
	return ConsumeSimpleItemsByUserId(
		p.NamespaceName,
		p.InventoryName,
		consumeCounts,
		ignoreBuff,
	)
}

func (p *SimpleInventoryModelRef) Grn() string {
	return NewJoin(
		":",
		[]string{
			"grn",
			"gs2",
			NewGetAttrRegion().String(),
			NewGetAttrOwnerId().String(),
			"inventory",
			p.NamespaceName,
			"simple",
			"model",
			p.InventoryName,
		},
	).String()
}

func (p *SimpleInventoryModelRef) GrnPointer() *string {
	grn := p.Grn()
	return &grn
}
