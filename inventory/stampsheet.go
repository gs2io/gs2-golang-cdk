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

func VerifyInventoryCurrentMaxCapacityByUserId(
	namespaceName string,
	inventoryName string,
	verifyType string,
	currentInventoryMaxCapacity int32,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["verifyType"] = verifyType
	properties["currentInventoryMaxCapacity"] = currentInventoryMaxCapacity
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2Inventory:VerifyInventoryCurrentMaxCapacityByUserId",
		Request: properties,
	}
}

func AddCapacityByUserId(
	namespaceName string,
	inventoryName string,
	addCapacityValue int32,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["addCapacityValue"] = addCapacityValue
	return AcquireAction{
		Action:  "Gs2Inventory:AddCapacityByUserId",
		Request: properties,
	}
}

func SetCapacityByUserId(
	namespaceName string,
	inventoryName string,
	newCapacityValue int32,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["newCapacityValue"] = newCapacityValue
	return AcquireAction{
		Action:  "Gs2Inventory:SetCapacityByUserId",
		Request: properties,
	}
}

func VerifyItemSetByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	verifyType string,
	count int64,
	itemSetName *string,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["verifyType"] = verifyType
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	properties["count"] = count
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2Inventory:VerifyItemSetByUserId",
		Request: properties,
	}
}

func ConsumeItemSetByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	consumeCount int64,
	itemSetName *string,
	ignoreBuff *bool,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["consumeCount"] = consumeCount
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return ConsumeAction{
		Action:  "Gs2Inventory:ConsumeItemSetByUserId",
		Request: properties,
	}
}

func AcquireItemSetByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	acquireCount int64,
	expiresAt *int64,
	createNewItemSet *bool,
	itemSetName *string,
	ignoreBuff *bool,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["acquireCount"] = acquireCount
	if expiresAt != nil {
		properties["expiresAt"] = expiresAt
	}
	if createNewItemSet != nil {
		properties["createNewItemSet"] = createNewItemSet
	}
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return AcquireAction{
		Action:  "Gs2Inventory:AcquireItemSetByUserId",
		Request: properties,
	}
}

func AcquireItemSetWithGradeByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	gradeModelId string,
	gradeValue int64,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["gradeModelId"] = gradeModelId
	properties["gradeValue"] = gradeValue
	return AcquireAction{
		Action:  "Gs2Inventory:AcquireItemSetWithGradeByUserId",
		Request: properties,
	}
}

func VerifyReferenceOfByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	referenceOf string,
	verifyType string,
	itemSetName *string,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	properties["referenceOf"] = referenceOf
	properties["verifyType"] = verifyType
	return VerifyAction{
		Action:  "Gs2Inventory:VerifyReferenceOfByUserId",
		Request: properties,
	}
}

func AddReferenceOfByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	referenceOf string,
	itemSetName *string,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	properties["referenceOf"] = referenceOf
	return AcquireAction{
		Action:  "Gs2Inventory:AddReferenceOfByUserId",
		Request: properties,
	}
}

func DeleteReferenceOfByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	referenceOf string,
	itemSetName *string,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	if itemSetName != nil {
		properties["itemSetName"] = itemSetName
	}
	properties["referenceOf"] = referenceOf
	return AcquireAction{
		Action:  "Gs2Inventory:DeleteReferenceOfByUserId",
		Request: properties,
	}
}

func VerifySimpleItemByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	verifyType string,
	count int64,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["verifyType"] = verifyType
	properties["count"] = count
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2Inventory:VerifySimpleItemByUserId",
		Request: properties,
	}
}

func ConsumeSimpleItemsByUserId(
	namespaceName string,
	inventoryName string,
	consumeCounts []ConsumeCount,
	ignoreBuff *bool,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["consumeCounts"] = consumeCounts
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return ConsumeAction{
		Action:  "Gs2Inventory:ConsumeSimpleItemsByUserId",
		Request: properties,
	}
}

func AcquireSimpleItemsByUserId(
	namespaceName string,
	inventoryName string,
	acquireCounts []AcquireCount,
	ignoreBuff *bool,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["acquireCounts"] = acquireCounts
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return AcquireAction{
		Action:  "Gs2Inventory:AcquireSimpleItemsByUserId",
		Request: properties,
	}
}

func SetSimpleItemsByUserId(
	namespaceName string,
	inventoryName string,
	counts []HeldCount,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["counts"] = counts
	return AcquireAction{
		Action:  "Gs2Inventory:SetSimpleItemsByUserId",
		Request: properties,
	}
}

func VerifyBigItemByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	verifyType string,
	count string,
	multiplyValueSpecifyingQuantity *bool,
) VerifyAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["verifyType"] = verifyType
	properties["count"] = count
	if multiplyValueSpecifyingQuantity != nil {
		properties["multiplyValueSpecifyingQuantity"] = multiplyValueSpecifyingQuantity
	}
	return VerifyAction{
		Action:  "Gs2Inventory:VerifyBigItemByUserId",
		Request: properties,
	}
}

func ConsumeBigItemByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	consumeCount string,
	ignoreBuff *bool,
) ConsumeAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["consumeCount"] = consumeCount
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return ConsumeAction{
		Action:  "Gs2Inventory:ConsumeBigItemByUserId",
		Request: properties,
	}
}

func AcquireBigItemByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	acquireCount string,
	ignoreBuff *bool,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["acquireCount"] = acquireCount
	if ignoreBuff != nil {
		properties["ignoreBuff"] = ignoreBuff
	}
	return AcquireAction{
		Action:  "Gs2Inventory:AcquireBigItemByUserId",
		Request: properties,
	}
}

func SetBigItemByUserId(
	namespaceName string,
	inventoryName string,
	itemName string,
	count string,
) AcquireAction {
	properties := map[string]interface{}{
		"userId": "#{userId}",
	}
	properties["namespaceName"] = namespaceName
	properties["inventoryName"] = inventoryName
	properties["itemName"] = itemName
	properties["count"] = count
	return AcquireAction{
		Action:  "Gs2Inventory:SetBigItemByUserId",
		Request: properties,
	}
}
