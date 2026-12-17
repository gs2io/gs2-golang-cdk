package version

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
	TransactionSetting                *TransactionSetting
	TransactionSettingV2              *TransactionSettingV2
	AssumeUserId                      string
	EnforceOnAllRequests              bool
	EnforcementExemptSecurityPolicyId *string
	AcceptVersionScript               *ScriptSetting
	CheckVersionTriggerScriptId       *string
	LogSetting                        *LogSetting
}

type NamespaceOptions struct {
	Description *string
	// Deprecated: this field is deprecated.
	TransactionSetting                *TransactionSetting
	TransactionSettingV2              *TransactionSettingV2
	EnforceOnAllRequests              bool
	EnforcementExemptSecurityPolicyId *string
	AcceptVersionScript               *ScriptSetting
	CheckVersionTriggerScriptId       *string
	LogSetting                        *LogSetting
}

func NewNamespace(
	stack *Stack,
	name string,
	assumeUserId string,
	options NamespaceOptions,
) *Namespace {
	data := Namespace{
		stack:                             stack,
		Name:                              name,
		AssumeUserId:                      assumeUserId,
		Description:                       options.Description,
		TransactionSetting:                options.TransactionSetting,
		TransactionSettingV2:              options.TransactionSettingV2,
		EnforceOnAllRequests:              options.EnforceOnAllRequests,
		EnforcementExemptSecurityPolicyId: options.EnforcementExemptSecurityPolicyId,
		AcceptVersionScript:               options.AcceptVersionScript,
		CheckVersionTriggerScriptId:       options.CheckVersionTriggerScriptId,
		LogSetting:                        options.LogSetting,
	}
	data.CdkResource = NewCdkResource(&data)
	stack.AddResource(&data.CdkResource)
	return &data
}

func (p *Namespace) ResourceName() string {
	return "Version_Namespace_" + p.Name
}

func (p *Namespace) ResourceType() string {
	return "GS2::Version::Namespace"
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
	properties["AssumeUserId"] = p.AssumeUserId
	properties["EnforceOnAllRequests"] = p.EnforceOnAllRequests
	if p.EnforcementExemptSecurityPolicyId != nil {
		properties["EnforcementExemptSecurityPolicyId"] = p.EnforcementExemptSecurityPolicyId
	}
	if p.AcceptVersionScript != nil {
		properties["AcceptVersionScript"] = p.AcceptVersionScript.Properties()
	}
	if p.CheckVersionTriggerScriptId != nil {
		properties["CheckVersionTriggerScriptId"] = p.CheckVersionTriggerScriptId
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
	versionModels []VersionModel,
	maintenanceModels []MaintenanceModel,

) *Namespace {
	NewCurrentMasterData(
		p.stack,
		p.Name,
		versionModels,
		maintenanceModels,
	).AddDependsOn(
		p,
	)
	return p
}
