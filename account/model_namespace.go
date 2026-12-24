package account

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

type Namespace struct {
	CdkResource
	stack       *Stack
	Name        string
	Description *string
	// Deprecated: this field is deprecated.
	TransactionSetting                      *TransactionSetting
	TransactionSettingV2                    *TransactionSettingV2
	ChangePasswordIfTakeOver                bool
	DifferentUserIdForLoginAndDataRetention bool
	CreateAccountScript                     *ScriptSetting
	AuthenticationScript                    *ScriptSetting
	CreateTakeOverScript                    *ScriptSetting
	DoTakeOverScript                        *ScriptSetting
	BanScript                               *ScriptSetting
	UnBanScript                             *ScriptSetting
	AccountDeletionSetting                  *AccountDeletionSetting
	RequestDeletionScript                   *ScriptSetting
	CancelDeletionScript                    *ScriptSetting
	ExecuteDeletionScript                   *ScriptSetting
	RevocationSetting                       *RevocationSetting
	LogSetting                              *LogSetting
}

type NamespaceOptions struct {
	Description *string
	// Deprecated: this field is deprecated.
	TransactionSetting                      *TransactionSetting
	TransactionSettingV2                    *TransactionSettingV2
	ChangePasswordIfTakeOver                bool
	DifferentUserIdForLoginAndDataRetention bool
	CreateAccountScript                     *ScriptSetting
	AuthenticationScript                    *ScriptSetting
	CreateTakeOverScript                    *ScriptSetting
	DoTakeOverScript                        *ScriptSetting
	BanScript                               *ScriptSetting
	UnBanScript                             *ScriptSetting
	AccountDeletionSetting                  *AccountDeletionSetting
	RequestDeletionScript                   *ScriptSetting
	CancelDeletionScript                    *ScriptSetting
	ExecuteDeletionScript                   *ScriptSetting
	RevocationSetting                       *RevocationSetting
	LogSetting                              *LogSetting
}

func NewNamespace(
	stack *Stack,
	name string,
	options NamespaceOptions,
) *Namespace {
	data := Namespace{
		stack:                                   stack,
		Name:                                    name,
		Description:                             options.Description,
		TransactionSetting:                      options.TransactionSetting,
		TransactionSettingV2:                    options.TransactionSettingV2,
		ChangePasswordIfTakeOver:                options.ChangePasswordIfTakeOver,
		DifferentUserIdForLoginAndDataRetention: options.DifferentUserIdForLoginAndDataRetention,
		CreateAccountScript:                     options.CreateAccountScript,
		AuthenticationScript:                    options.AuthenticationScript,
		CreateTakeOverScript:                    options.CreateTakeOverScript,
		DoTakeOverScript:                        options.DoTakeOverScript,
		BanScript:                               options.BanScript,
		UnBanScript:                             options.UnBanScript,
		AccountDeletionSetting:                  options.AccountDeletionSetting,
		RequestDeletionScript:                   options.RequestDeletionScript,
		CancelDeletionScript:                    options.CancelDeletionScript,
		ExecuteDeletionScript:                   options.ExecuteDeletionScript,
		RevocationSetting:                       options.RevocationSetting,
		LogSetting:                              options.LogSetting,
	}
	data.CdkResource = NewCdkResource(&data)
	stack.AddResource(&data.CdkResource)
	return &data
}

func (p *Namespace) ResourceName() string {
	return "Account_Namespace_" + p.Name
}

func (p *Namespace) ResourceType() string {
	return "GS2::Account::Namespace"
}

func (p *Namespace) Properties() map[string]interface{} {
	properties := map[string]interface{}{}
	properties["Name"] = p.Name
	if p.Description != nil {
		properties["Description"] = p.Description
	}
	if p.TransactionSetting != nil {
		properties["TransactionSetting"] = p.TransactionSetting.Properties()
	}
	if p.TransactionSettingV2 != nil {
		properties["TransactionSettingV2"] = p.TransactionSettingV2.Properties()
	}
	properties["ChangePasswordIfTakeOver"] = p.ChangePasswordIfTakeOver
	properties["DifferentUserIdForLoginAndDataRetention"] = p.DifferentUserIdForLoginAndDataRetention
	if p.CreateAccountScript != nil {
		properties["CreateAccountScript"] = p.CreateAccountScript.Properties()
	}
	if p.AuthenticationScript != nil {
		properties["AuthenticationScript"] = p.AuthenticationScript.Properties()
	}
	if p.CreateTakeOverScript != nil {
		properties["CreateTakeOverScript"] = p.CreateTakeOverScript.Properties()
	}
	if p.DoTakeOverScript != nil {
		properties["DoTakeOverScript"] = p.DoTakeOverScript.Properties()
	}
	if p.BanScript != nil {
		properties["BanScript"] = p.BanScript.Properties()
	}
	if p.UnBanScript != nil {
		properties["UnBanScript"] = p.UnBanScript.Properties()
	}
	if p.AccountDeletionSetting != nil {
		properties["AccountDeletionSetting"] = p.AccountDeletionSetting.Properties()
	}
	if p.RequestDeletionScript != nil {
		properties["RequestDeletionScript"] = p.RequestDeletionScript.Properties()
	}
	if p.CancelDeletionScript != nil {
		properties["CancelDeletionScript"] = p.CancelDeletionScript.Properties()
	}
	if p.ExecuteDeletionScript != nil {
		properties["ExecuteDeletionScript"] = p.ExecuteDeletionScript.Properties()
	}
	if p.RevocationSetting != nil {
		properties["RevocationSetting"] = p.RevocationSetting.Properties()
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
	takeOverTypeModels []TakeOverTypeModel,

) *Namespace {
	NewCurrentMasterData(
		p.stack,
		p.Name,
		takeOverTypeModels,
	).AddDependsOn(
		p,
	)
	return p
}
