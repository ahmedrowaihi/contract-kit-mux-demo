package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class FindBestThumbnailsBinding(
    @SerialName("reference_id") public val referenceId: String,
    public val workflow: FindBestThumbnailsBinding_Workflow,
    public val inputs: List<String>? = null,
    public val params: FindBestThumbnailsBindingParameters? = null,
)
