package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class SourceMuxApiCreateTrack(
    public val via: SourceMuxApiCreateTrack_Via,
    public val action: SourceMuxApiCreateTrack_Action,
    public val params: SourceMuxApiCreateTrackParams,
)
