/*
 * Copyright (c) HashiCorp, Inc.
 * SPDX-License-Identifier: MPL-2.0
 */

package tests

import AzureRM
import org.junit.Assert.assertTrue
import org.junit.Test

class VcsTests {
    @Test
    fun buildsHaveCleanCheckOut() {
        val project = AzureRM("public", TestConfiguration())
        project.buildTypes.forEach { bt ->
            if (bt.id.toString().contains("GITHUB_REPORTER")) {
                assertTrue("Reporter build '${bt.id}' must not attach any VCS roots", bt.vcs.entries.isEmpty())
                return@forEach
            }
            assertTrue("Build '${bt.id}' doesn't use clean checkout", bt.vcs.cleanCheckout)
        }
    }
}
