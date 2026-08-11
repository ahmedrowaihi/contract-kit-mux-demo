package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class CreateDirectiveRequest(
    public val name: String,
    public val subject: DirectiveSubject,
    public val resources: List<Any>? = null,
    public val workflows: List<WorkflowBinding>,
)
