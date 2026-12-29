/*
 * Copyright IBM Corp. 2014, 2026
 * SPDX-License-Identifier: MPL-2.0
 */

import jetbrains.buildServer.configs.kotlin.BuildType
import jetbrains.buildServer.configs.kotlin.triggers.finishBuildTrigger

fun githubReporterBuildConfiguration(
    providerName: String,
    environment: String,
    config: ClientConfiguration,
    watchedBuildConfigs: List<BuildType>,
    runWithBetaVersion: Boolean = false
): BuildType {
    return BuildType {
        if (runWithBetaVersion) {
            id("%s_BETA_VERSION_GITHUB_REPORTER_%s".format(providerName.uppercase(), environment.uppercase()))
            name = "! Post PR Results (Beta)"
        } else {
            id("%s_GITHUB_REPORTER_%s".format(providerName.uppercase(), environment.uppercase()))
            name = "! Post PR Results"
        }

        // Intentionally has NO VCS root: never checks out untrusted PR code.
        // post_github_comment.sh is embedded at Kotlin DSL compile time from main.

        steps {
            PostTestResultsToGitHubPullRequest()
        }

        failureConditions {
            errorMessage = true
        }

        triggers {
            watchedBuildConfigs.forEach { watched ->
                finishBuildTrigger {
                    buildType = "${watched.id?.value}"
                    successfulOnly = false
                    branchFilter = "+:refs/pull/*/merge"
                }
            }
        }

        params {
            ConfigureGitHubCommentParameters(config)
            ReadOnlySettings()
        }
    }
}
