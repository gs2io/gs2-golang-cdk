package money2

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

type NamespaceCurrencyUsagePriority string

const NamespaceCurrencyUsagePriorityPrioritizeFree = NamespaceCurrencyUsagePriority("PrioritizeFree")
const NamespaceCurrencyUsagePriorityPrioritizePaid = NamespaceCurrencyUsagePriority("PrioritizePaid")

func (p NamespaceCurrencyUsagePriority) Pointer() *NamespaceCurrencyUsagePriority {
	return &p
}

type Namespace struct {
	CdkResource
	stack                 *Stack
	Name                  string
	CurrencyUsagePriority NamespaceCurrencyUsagePriority
	Description           *string
	// Deprecated: this field is deprecated.
	TransactionSetting                   *TransactionSetting
	TransactionSettingV2                 *TransactionSettingV2
	SharedFreeCurrency                   bool
	PlatformSetting                      PlatformSetting
	DepositBalanceScript                 *ScriptSetting
	WithdrawBalanceScript                *ScriptSetting
	VerifyReceiptScript                  *ScriptSetting
	SubscribeScript                      *string
	RenewScript                          *string
	UnsubscribeScript                    *string
	TakeOverScript                       *ScriptSetting
	RefundScript                         *string
	ChangeSubscriptionStatusNotification *NotificationSetting
	LogSetting                           *LogSetting
}

type NamespaceOptions struct {
	Description *string
	// Deprecated: this field is deprecated.
	TransactionSetting                   *TransactionSetting
	TransactionSettingV2                 *TransactionSettingV2
	DepositBalanceScript                 *ScriptSetting
	WithdrawBalanceScript                *ScriptSetting
	VerifyReceiptScript                  *ScriptSetting
	SubscribeScript                      *string
	RenewScript                          *string
	UnsubscribeScript                    *string
	TakeOverScript                       *ScriptSetting
	RefundScript                         *string
	ChangeSubscriptionStatusNotification *NotificationSetting
	LogSetting                           *LogSetting
}

func NewNamespace(
	stack *Stack,
	name string,
	currencyUsagePriority NamespaceCurrencyUsagePriority,
	sharedFreeCurrency bool,
	platformSetting PlatformSetting,
	options NamespaceOptions,
) *Namespace {
	data := Namespace{
		stack:                                stack,
		Name:                                 name,
		CurrencyUsagePriority:                currencyUsagePriority,
		SharedFreeCurrency:                   sharedFreeCurrency,
		PlatformSetting:                      platformSetting,
		Description:                          options.Description,
		TransactionSetting:                   options.TransactionSetting,
		TransactionSettingV2:                 options.TransactionSettingV2,
		DepositBalanceScript:                 options.DepositBalanceScript,
		WithdrawBalanceScript:                options.WithdrawBalanceScript,
		VerifyReceiptScript:                  options.VerifyReceiptScript,
		SubscribeScript:                      options.SubscribeScript,
		RenewScript:                          options.RenewScript,
		UnsubscribeScript:                    options.UnsubscribeScript,
		TakeOverScript:                       options.TakeOverScript,
		RefundScript:                         options.RefundScript,
		ChangeSubscriptionStatusNotification: options.ChangeSubscriptionStatusNotification,
		LogSetting:                           options.LogSetting,
	}
	data.CdkResource = NewCdkResource(&data)
	stack.AddResource(&data.CdkResource)
	return &data
}

func (p *Namespace) ResourceName() string {
	return "Money2_Namespace_" + p.Name
}

func (p *Namespace) ResourceType() string {
	return "GS2::Money2::Namespace"
}

func (p *Namespace) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Name"] = p.Name
	properties["CurrencyUsagePriority"] = p.CurrencyUsagePriority
	if p.Description != nil {
		properties["Description"] = p.Description
	}
	if p.TransactionSetting != nil {
		properties["TransactionSetting"] = p.TransactionSetting.Properties()
	}
	if p.TransactionSettingV2 != nil {
		properties["TransactionSettingV2"] = p.TransactionSettingV2.Properties()
	}
	properties["SharedFreeCurrency"] = p.SharedFreeCurrency
	properties["PlatformSetting"] = p.PlatformSetting.Properties()
	if p.DepositBalanceScript != nil {
		properties["DepositBalanceScript"] = p.DepositBalanceScript.Properties()
	}
	if p.WithdrawBalanceScript != nil {
		properties["WithdrawBalanceScript"] = p.WithdrawBalanceScript.Properties()
	}
	if p.VerifyReceiptScript != nil {
		properties["VerifyReceiptScript"] = p.VerifyReceiptScript.Properties()
	}
	if p.SubscribeScript != nil {
		properties["SubscribeScript"] = p.SubscribeScript
	}
	if p.RenewScript != nil {
		properties["RenewScript"] = p.RenewScript
	}
	if p.UnsubscribeScript != nil {
		properties["UnsubscribeScript"] = p.UnsubscribeScript
	}
	if p.TakeOverScript != nil {
		properties["TakeOverScript"] = p.TakeOverScript.Properties()
	}
	if p.RefundScript != nil {
		properties["RefundScript"] = p.RefundScript
	}
	if p.ChangeSubscriptionStatusNotification != nil {
		properties["ChangeSubscriptionStatusNotification"] = p.ChangeSubscriptionStatusNotification.Properties()
	}
	if p.LogSetting != nil {
		properties["LogSetting"] = p.LogSetting.Properties()
	}
	return properties
}

func (p *Namespace) Ref() NamespaceRef {
	return NamespaceRef{
		NamespaceName: p.Name,
	}
}

func (p *Namespace) GetAttrNamespaceId() GetAttr {
	return NewGetAttrByResource(
		p,
		"Item.NamespaceId",
	)
}

func (p *Namespace) MasterData(
	storeContentModels []StoreContentModel,
	storeSubscriptionContentModels []StoreSubscriptionContentModel,

) *Namespace {
	NewCurrentMasterData(
		p.stack,
		p.Name,
		storeContentModels,
		storeSubscriptionContentModels,
	).AddDependsOn(
		p,
	)
	return p
}
