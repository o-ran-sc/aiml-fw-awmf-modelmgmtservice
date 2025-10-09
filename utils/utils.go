/*
==================================================================================
Copyright (c) 2025 Samsung Electronics Co., Ltd. All Rights Reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
==================================================================================
*/
package utils

import (
	"fmt"
	"strconv"
	"strings"

	"gerrit.o-ran-sc.org/r/aiml-fw/awmf/modelmgmtservice/logging"
)

func IncrementArtifactVersion(artifactVersion string) (string, error) {
	parts := strings.Split(artifactVersion, ".")
	if len(parts) != 3 {
		logging.ERROR("invalid artifactVersion format: " + artifactVersion)
		return "", fmt.Errorf("invalid artifactVersion format: %s", artifactVersion)
	}

	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	patch, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		logging.ERROR(fmt.Sprintf("failed to parse artifactVersion numbers: %v, %v, %v", err1, err2, err3))
		return "", fmt.Errorf("failed to parse artifactVersion numbers: %v, %v, %v", err1, err2, err3)
	}

	// Increment logic
	if artifactVersion == "0.0.0" {
		// Modify to 1.0.0
		major = 1
		minor = 0
		patch = 0
	} else {
		// Change from 1.x.0 to 1.(x + 1).0
		minor += 1
	}

	// Construct new version string
	newArtifactVersion := fmt.Sprintf("%d.%d.%d", major, minor, patch)
	return newArtifactVersion, nil
}
