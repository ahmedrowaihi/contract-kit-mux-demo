package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class AskQuestionsJobParameters(
    @SerialName("asset_id") public val assetId: String,
    public val questions: List<AskQuestionsJobParameters_Questions>,
    @SerialName("language_code") public val languageCode: String? = null,
)
