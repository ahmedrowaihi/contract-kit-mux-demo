package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class WebhookAskQuestionsJob_Parameters(
    @SerialName("asset_id") public val assetId: String,
    public val questions: List<WebhookAskQuestionsJob_Parameters_Questions>,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("max_free_form_answer_length") public val maxFreeFormAnswerLength: Int? = null,
)
