package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class ListLiveStreamsResponse(
    public val data: List<LiveStream>,
)
