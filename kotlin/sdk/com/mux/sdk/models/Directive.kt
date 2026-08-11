package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class Directive(
    public val id: String,
    public val name: String,
    public val subject: DirectiveSubject,
    public val resources: List<Any>,
    public val workflows: List<WorkflowBinding>,
    @SerialName("created_at") public val createdAt: Int,
    @SerialName("updated_at") public val updatedAt: Int,
)
