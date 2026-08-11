package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindScenesBinding_Workflow(
    public val raw: String,
) {
    @SerialName("find-scenes") FIND_SCENES("find-scenes"),
}
