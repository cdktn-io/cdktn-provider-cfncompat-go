// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datacfncompatsecretsmanagersecretvalue

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataCfncompatSecretsmanagerSecretValueConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The name or ARN of the secret -- the `secret-id` segment of the dynamic reference.
	//
	// A secret in **another AWS account** must be given as its full ARN, exactly as CloudFormation requires.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value#secret_id DataCfncompatSecretsmanagerSecretValue#secret_id}
	SecretId *string `field:"required" json:"secretId" yaml:"secretId"`
	// The key of the key/value pair inside the JSON `SecretString` whose value to return -- the `json-key` segment.
	//
	// Unset returns the entire `SecretString`.
	//
	// The secret must then parse as a JSON **object** and contain the key; either failure is an error, as it is in CloudFormation. The key's value may be a JSON string, number or boolean (rendered as written); an object, array or `null` is an error, since there is no single string to substitute.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value#json_key DataCfncompatSecretsmanagerSecretValue#json_key}
	JsonKey *string `field:"optional" json:"jsonKey" yaml:"jsonKey"`
	// Suppress the per-read warning that the resolved secret is stored in Terraform state. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value#suppress_state_warning DataCfncompatSecretsmanagerSecretValue#suppress_state_warning}
	SuppressStateWarning interface{} `field:"optional" json:"suppressStateWarning" yaml:"suppressStateWarning"`
	// The unique identifier of the secret version to read -- the `version-id` segment.
	//
	// See `version_stage` for how the two interact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value#version_id DataCfncompatSecretsmanagerSecretValue#version_id}
	VersionId *string `field:"optional" json:"versionId" yaml:"versionId"`
	// The staging label of the secret version to read -- the `version-stage` segment.
	//
	// When neither `version_stage` nor `version_id` is set, Secrets Manager returns the `AWSCURRENT` version, which is also CloudFormation's default.
	//
	// Both `version_stage` and `version_id` may be set: `GetSecretValue` then requires that the stage actually be attached to that version and errors if it is not. That is the API's own rule and this data source passes both through unchanged. Prefer setting neither, so secret rotation works without a configuration change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value#version_stage DataCfncompatSecretsmanagerSecretValue#version_stage}
	VersionStage *string `field:"optional" json:"versionStage" yaml:"versionStage"`
}

