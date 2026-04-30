package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class ListIncidents_Param_Severity(
    public val raw: String,
) {
    @SerialName("warning") WARNING("warning"),
    @SerialName("alert") ALERT("alert"),
}
