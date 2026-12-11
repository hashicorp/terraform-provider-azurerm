import jetbrains.buildServer.configs.kotlin.*

class serviceDetails(name: String, displayName: String, environment: String, vcsRootId : String) {
    val packageName = name
    val displayName = displayName
    val environment = environment
    val vcsRootId = vcsRootId

    fun buildConfiguration(providerName : String, nightlyTestsEnabled: Boolean, parallelism: Int, maxConcurrentBuilds: Int, maxConcurrentBuildsPerBranch: Int, daysOfWeek: String, daysOfMonth: String, timeout: Int, disableTriggers: Boolean, runWithBetaVersion: Boolean) : BuildType {
        return BuildType {
            // TC needs a consistent ID for dynamically generated packages
            id(uniqueID(providerName, runWithBetaVersion))

            name = "%s - Acceptance Tests".format(displayName)

            maxRunningBuilds = maxConcurrentBuilds
            maxRunningBuildsPerBranch = "*:%d".format(maxConcurrentBuildsPerBranch)

            vcs {
                root(rootId = AbsoluteId(vcsRootId))
                cleanCheckout = true
            }

            steps {
                CheckScheduleConstraints()
                SetBuildStartTime()
                ConfigureGoEnv()
                DownloadTerraformBinary()
                DownloadTerraformProviders()
                PrepareGoCache()
                RunAcceptanceTests()
                PostTestResultsToGitHubPullRequest()
            }

            failureConditions {
                errorMessage = true
                executionTimeoutMin = 60 * timeout
            }

            features {
                Golang()
            }

            params {
                TerraformAcceptanceTestParameters(parallelism, "TestAcc", timeout)
                TerraformAcceptanceTestsFlag()
                TerraformCoreBinaryTesting()
                TerraformProviderMirror()
                TerraformShouldPanicForSchemaErrors()
                ReadOnlySettings()
                WorkingDirectory(packageName)
                GoCache()
                BuildStartTime()
                text("DAYS_OF_WEEK", daysOfWeek)
                text("DISABLE_TRIGGERS", disableTriggers.toString())
                scriptVariable("DAYS_OF_WEEK")
                scriptVariable("DISABLE_TRIGGERS")
                text("env.SCHEDULE_MATCHES", "true")
                text("env.IS_NIGHTLY_RUN", "false")
            }

            // Triggers are now managed by the top-level Composite Build Chain
        }
    }

    fun uniqueID(provider : String, runWithBetaVersion: Boolean ) : String {
        if (runWithBetaVersion) {
            return "%s_BETA_VERSION_SERVICE_%s_%s".format(provider.uppercase(), environment.uppercase(), packageName.uppercase())
        }
        return "%s_SERVICE_%s_%s".format(provider.uppercase(), environment.uppercase(), packageName.uppercase())
    }
}
