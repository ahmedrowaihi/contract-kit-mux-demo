package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class DirectiveRunDetail_Status(
    public val raw: String,
) {
    @SerialName("pending") PENDING("pending"),
    @SerialName("dispatching") DISPATCHING("dispatching"),
    @SerialName("running") RUNNING("running"),
    @SerialName("waiting") WAITING("waiting"),
    @SerialName("completed") COMPLETED("completed"),
    @SerialName("partial") PARTIAL("partial"),
    @SerialName("errored") ERRORED("errored"),
}
