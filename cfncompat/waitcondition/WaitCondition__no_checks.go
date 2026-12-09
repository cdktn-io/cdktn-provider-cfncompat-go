// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package waitcondition

// Building without runtime type checking enabled, so all the below just return nil

func (w *jsiiProxy_WaitCondition) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateImportFromParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateMoveToIdParameters(id *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validatePutTargetParameters(value *WaitConditionTarget) error {
	return nil
}

func (w *jsiiProxy_WaitCondition) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateWaitCondition_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateWaitCondition_IsConstructParameters(x interface{}) error {
	return nil
}

func validateWaitCondition_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateWaitCondition_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetHandleIdParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetSignalCountParameters(val *float64) error {
	return nil
}

func (j *jsiiProxy_WaitCondition) validateSetTimeoutParameters(val *float64) error {
	return nil
}

func validateNewWaitConditionParameters(scope constructs.Construct, id *string, config *WaitConditionConfig) error {
	return nil
}

