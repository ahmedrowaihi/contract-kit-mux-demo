package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class WhoAmIResponse(
    public val data: WhoAmIResponse_Data,
)
