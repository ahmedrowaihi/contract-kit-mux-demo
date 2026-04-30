package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListUploadsResponse(
    public val data: List<Upload>,
)
