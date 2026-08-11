package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiRequestShots(
    public val via: SourceMuxApiRequestShots_Via,
    public val action: SourceMuxApiRequestShots_Action,
    public val params: SourceMuxApiRequestShotsParams? = null,
)
