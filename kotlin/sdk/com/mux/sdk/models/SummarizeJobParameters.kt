package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public data class SummarizeJobParameters(
    @SerialName("asset_id") public val assetId: String,
    public val tone: SummarizeJobParameters_Tone? = null,
    @SerialName("output_steering") public val outputSteering: SummarizeOutputSteering? = null,
    @SerialName("prompt_overrides") public val promptOverrides: SummarizeJobParameters_PromptOverrides? = null,
    @SerialName("title_length") public val titleLength: Int? = null,
    @SerialName("description_length") public val descriptionLength: Int? = null,
    @SerialName("tag_count") public val tagCount: Int? = null,
    @SerialName("language_code") public val languageCode: String? = null,
    @SerialName("output_language_code") public val outputLanguageCode: String? = null,
    @SerialName("update_asset_meta") public val updateAssetMeta: Boolean? = null,
)
