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

func VerifyCounterValueByUserId(
	namespaceName string,
	counterName string,
	verifyType string,
	targetId *string,
	value *int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	properties["verifyType"] = verifyType
	if value != nil {
		properties["value"] = value
	}
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2GlobalCounter:VerifyCounterValueByUserId",
		Request: properties,
	}
}

func VerifyContributionByUserId(
	namespaceName string,
	counterName string,
	verifyType string,
	targetId *string,
	value *int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	properties["verifyType"] = verifyType
	if value != nil {
		properties["value"] = value
	}
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2GlobalCounter:VerifyContributionByUserId",
		Request: properties,
	}
}

func CountUpByUserId(
	namespaceName string,
	counterName string,
	targetId *string,
	countUpValue *int64,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	if countUpValue != nil {
		properties["countUpValue"] = countUpValue
	}
	return ConsumeAction{
		Action:  "Gs2GlobalCounter:CountUpByUserId",
		Request: properties,
	}
}

func DecreaseByUserId(
	namespaceName string,
	counterName string,
	value int64,
	targetId *string,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	properties["value"] = value
	return ConsumeAction{
		Action:  "Gs2GlobalCounter:DecreaseByUserId",
		Request: properties,
	}
}

func IncreaseByUserId(
	namespaceName string,
	counterName string,
	value int64,
	targetId *string,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	properties["value"] = value
	return AcquireAction{
		Action:  "Gs2GlobalCounter:IncreaseByUserId",
		Request: properties,
	}
}

func MarkReceivedByUserId(
	namespaceName string,
	counterName string,
	threshold int64,
	targetId *string,
	season *int64,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["counterName"] = counterName
	if targetId != nil {
		properties["targetId"] = targetId
	}
	if season != nil {
		properties["season"] = season
	}
	properties["threshold"] = threshold
	return ConsumeAction{
		Action:  "Gs2GlobalCounter:MarkReceivedByUserId",
		Request: properties,
	}
}
