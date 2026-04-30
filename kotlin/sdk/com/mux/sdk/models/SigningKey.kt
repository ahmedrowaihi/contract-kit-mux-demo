package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SigningKey(
    public val id: String,
    @SerialName("created_at") public val createdAt: String,
    @SerialName("private_key") public val privateKey: ByteArray? = null,
)
