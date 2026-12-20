package globalCounter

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

type NamespaceRef struct {
	NamespaceName string
}

func (p *NamespaceRef) CounterModel(
	counterName string,
) *CounterModelRef {
	return &CounterModelRef{
		NamespaceName: p.NamespaceName,
		CounterName:   counterName,
	}
}

func (p *NamespaceRef) Increase(
	counterName string,
	value int64,
	targetId *string,
) AcquireAction {
	return IncreaseByUserId(
		p.NamespaceName,
		counterName,
		value,
		targetId,
	)
}

func (p *NamespaceRef) CountUp(
	counterName string,
	targetId *string,
	countUpValue *int64,
) ConsumeAction {
	return CountUpByUserId(
		p.NamespaceName,
		counterName,
		targetId,
		countUpValue,
	)
}

func (p *NamespaceRef) Decrease(
	counterName string,
	value int64,
	targetId *string,
) ConsumeAction {
	return DecreaseByUserId(
		p.NamespaceName,
		counterName,
		value,
		targetId,
	)
}

func (p *NamespaceRef) VerifyCounterValue(
	counterName string,
	verifyType string,
	targetId *string,
	value *int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	return VerifyCounterValueByUserId(
		p.NamespaceName,
		counterName,
		verifyType,
		targetId,
		value,
		multiplyValueSpecifyingQuantity,
	)
}

func (p *NamespaceRef) VerifyContribution(
	counterName string,
	verifyType string,
	targetId *string,
	value *int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	return VerifyContributionByUserId(
		p.NamespaceName,
		counterName,
		verifyType,
		targetId,
		value,
		multiplyValueSpecifyingQuantity,
	)
}

func (p *NamespaceRef) Grn() string {
	return NewJoin(
		":",
		[]string{
			"grn",
			"gs2",
			NewGetAttrRegion().String(),
			NewGetAttrOwnerId().String(),
			"globalCounter",
			p.NamespaceName,
		},
	).String()
}

func (p *NamespaceRef) GrnPointer() *string {
	grn := p.Grn()
	return &grn
}
