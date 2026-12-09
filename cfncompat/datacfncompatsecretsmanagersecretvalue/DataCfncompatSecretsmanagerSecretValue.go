// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datacfncompatsecretsmanagersecretvalue

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/jsii"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktn-io/cdktn-provider-cfncompat-go/cfncompat/v2/datacfncompatsecretsmanagersecretvalue/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

// Represents a {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value cfncompat_secretsmanager_secret_value}.
type DataCfncompatSecretsmanagerSecretValue interface {
	cdktn.TerraformDataSource
	Arn() *string
	// Experimental.
	CdktfStack() cdktn.TerraformStack
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	// Experimental.
	Count() interface{}
	// Experimental.
	SetCount(val interface{})
	CreatedDate() *string
	// Experimental.
	DependsOn() *[]*string
	// Experimental.
	SetDependsOn(val *[]*string)
	// Experimental.
	ForEach() cdktn.ITerraformIterator
	// Experimental.
	SetForEach(val cdktn.ITerraformIterator)
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	Id() *string
	JsonKey() *string
	SetJsonKey(val *string)
	JsonKeyInput() *string
	// Experimental.
	Lifecycle() *cdktn.TerraformResourceLifecycle
	// Experimental.
	SetLifecycle(val *cdktn.TerraformResourceLifecycle)
	Name() *string
	// The tree node.
	Node() constructs.Node
	// Experimental.
	Provider() cdktn.TerraformProvider
	// Experimental.
	SetProvider(val cdktn.TerraformProvider)
	// Experimental.
	RawOverrides() interface{}
	ResolvedVersionId() *string
	SecretId() *string
	SetSecretId(val *string)
	SecretIdInput() *string
	SuppressStateWarning() interface{}
	SetSuppressStateWarning(val interface{})
	SuppressStateWarningInput() interface{}
	// Experimental.
	TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformMetaArguments() *map[string]interface{}
	// Experimental.
	TerraformResourceType() *string
	Value() *string
	VersionId() *string
	SetVersionId(val *string)
	VersionIdInput() *string
	VersionStage() *string
	SetVersionStage(val *string)
	VersionStageInput() *string
	VersionStages() *[]*string
	// Experimental.
	AddOverride(path *string, value interface{})
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	// Registers a synth-time validation that the project's declared targetVersions admit the given provider-protocol feature family.
	//
	// Called by generated provider bindings when a versioned feature is
	// structurally in use - the element's existence in the construct tree
	// already implies the feature is used, e.g. constructing a
	// `TerraformEphemeralResource` at all - so, unlike
	// `_registerResolveDiscoveredProviderFeatureUsage`, this registration is
	// never deactivated by `_resetResolveDiscoveredProviderFeatureUsage`. Not
	// intended to be called directly by user code. Lives on `TerraformElement`
	// (rather than `TerraformResource`) so it covers any element subclass
	// that needs it.
	// Experimental.
	RegisterProviderFeatureUsage(feature cdktn.ProviderFeature)
	ResetJsonKey()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetSuppressStateWarning()
	ResetVersionId()
	ResetVersionStage()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for DataCfncompatSecretsmanagerSecretValue
type jsiiProxy_DataCfncompatSecretsmanagerSecretValue struct {
	internal.Type__cdktnTerraformDataSource
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Arn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"arn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) CdktfStack() cdktn.TerraformStack {
	var returns cdktn.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Count() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"count",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) CreatedDate() *string {
	var returns *string
	_jsii_.Get(
		j,
		"createdDate",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) DependsOn() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"dependsOn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ForEach() cdktn.ITerraformIterator {
	var returns cdktn.ITerraformIterator
	_jsii_.Get(
		j,
		"forEach",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Id() *string {
	var returns *string
	_jsii_.Get(
		j,
		"id",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) JsonKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jsonKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) JsonKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jsonKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Lifecycle() *cdktn.TerraformResourceLifecycle {
	var returns *cdktn.TerraformResourceLifecycle
	_jsii_.Get(
		j,
		"lifecycle",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Provider() cdktn.TerraformProvider {
	var returns cdktn.TerraformProvider
	_jsii_.Get(
		j,
		"provider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResolvedVersionId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resolvedVersionId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SecretId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"secretId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SecretIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"secretIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SuppressStateWarning() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"suppressStateWarning",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SuppressStateWarningInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"suppressStateWarningInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) TerraformGeneratorMetadata() *cdktn.TerraformProviderGeneratorMetadata {
	var returns *cdktn.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) TerraformMetaArguments() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"terraformMetaArguments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) Value() *string {
	var returns *string
	_jsii_.Get(
		j,
		"value",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) VersionId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"versionId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) VersionIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"versionIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) VersionStage() *string {
	var returns *string
	_jsii_.Get(
		j,
		"versionStage",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) VersionStageInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"versionStageInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) VersionStages() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"versionStages",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value cfncompat_secretsmanager_secret_value} Data Source.
func NewDataCfncompatSecretsmanagerSecretValue(scope constructs.Construct, id *string, config *DataCfncompatSecretsmanagerSecretValueConfig) DataCfncompatSecretsmanagerSecretValue {
	_init_.Initialize()

	if err := validateNewDataCfncompatSecretsmanagerSecretValueParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataCfncompatSecretsmanagerSecretValue{}

	_jsii_.Create(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/cdktn-io/cfncompat/0.4.0/docs/data-sources/secretsmanager_secret_value cfncompat_secretsmanager_secret_value} Data Source.
func NewDataCfncompatSecretsmanagerSecretValue_Override(d DataCfncompatSecretsmanagerSecretValue, scope constructs.Construct, id *string, config *DataCfncompatSecretsmanagerSecretValueConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		[]interface{}{scope, id, config},
		d,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetCount(val interface{}) {
	if err := j.validateSetCountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"count",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetDependsOn(val *[]*string) {
	_jsii_.Set(
		j,
		"dependsOn",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetForEach(val cdktn.ITerraformIterator) {
	_jsii_.Set(
		j,
		"forEach",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetJsonKey(val *string) {
	if err := j.validateSetJsonKeyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"jsonKey",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetLifecycle(val *cdktn.TerraformResourceLifecycle) {
	if err := j.validateSetLifecycleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"lifecycle",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetProvider(val cdktn.TerraformProvider) {
	_jsii_.Set(
		j,
		"provider",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetSecretId(val *string) {
	if err := j.validateSetSecretIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"secretId",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetSuppressStateWarning(val interface{}) {
	if err := j.validateSetSuppressStateWarningParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"suppressStateWarning",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetVersionId(val *string) {
	if err := j.validateSetVersionIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"versionId",
		val,
	)
}

func (j *jsiiProxy_DataCfncompatSecretsmanagerSecretValue)SetVersionStage(val *string) {
	if err := j.validateSetVersionStageParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"versionStage",
		val,
	)
}

// Generates CDKTN code for importing a DataCfncompatSecretsmanagerSecretValue resource upon running "cdktn plan <stack-name>".
func DataCfncompatSecretsmanagerSecretValue_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktn.TerraformProvider) cdktn.ImportableResource {
	_init_.Initialize()

	if err := validateDataCfncompatSecretsmanagerSecretValue_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktn.ImportableResource

	_jsii_.StaticInvoke(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func DataCfncompatSecretsmanagerSecretValue_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataCfncompatSecretsmanagerSecretValue_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataCfncompatSecretsmanagerSecretValue_IsTerraformDataSource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataCfncompatSecretsmanagerSecretValue_IsTerraformDataSourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		"isTerraformDataSource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func DataCfncompatSecretsmanagerSecretValue_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateDataCfncompatSecretsmanagerSecretValue_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func DataCfncompatSecretsmanagerSecretValue_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"@cdktn/provider-cfncompat.dataCfncompatSecretsmanagerSecretValue.DataCfncompatSecretsmanagerSecretValue",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) AddOverride(path *string, value interface{}) {
	if err := d.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) OverrideLogicalId(newLogicalId *string) {
	if err := d.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) RegisterProviderFeatureUsage(feature cdktn.ProviderFeature) {
	if err := d.validateRegisterProviderFeatureUsageParameters(feature); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"registerProviderFeatureUsage",
		[]interface{}{feature},
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResetJsonKey() {
	_jsii_.InvokeVoid(
		d,
		"resetJsonKey",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		d,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResetSuppressStateWarning() {
	_jsii_.InvokeVoid(
		d,
		"resetSuppressStateWarning",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResetVersionId() {
	_jsii_.InvokeVoid(
		d,
		"resetVersionId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ResetVersionStage() {
	_jsii_.InvokeVoid(
		d,
		"resetVersionStage",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		d,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataCfncompatSecretsmanagerSecretValue) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		d,
		"with",
		args,
		&returns,
	)

	return returns
}

