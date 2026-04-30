package com.mux.sdk.models

import kotlinx.serialization.Serializable

@Serializable
public data class InputInfo(
    public val settings: InputSettings? = null,
    public val file: InputFile? = null,
)
