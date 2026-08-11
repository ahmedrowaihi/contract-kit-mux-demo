package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindKeyMomentsBinding_Workflow(
    public val raw: String,
) {
    @SerialName("find-key-moments") FIND_KEY_MOMENTS("find-key-moments"),
}
