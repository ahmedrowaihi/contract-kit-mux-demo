package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class NodeStateWaitingForResources_Status(
    public val raw: String,
) {
    @SerialName("waiting_for_resources") WAITING_FOR_RESOURCES("waiting_for_resources"),
}
