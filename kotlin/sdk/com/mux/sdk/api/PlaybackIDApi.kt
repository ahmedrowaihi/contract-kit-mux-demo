package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface PlaybackIDApi {
    /** GET /video/v1/playback-ids/{PLAYBACK_ID} */
    suspend fun getAssetOrLivestreamId(
        PLAYBACKID: String,
        options: RequestOptions
    ): GetAssetOrLiveStreamIdResponse

    /** GET /video/v1/playback-ids/{PLAYBACK_ID} */
    suspend fun getAssetOrLivestreamIdWithResponse(
        PLAYBACKID: String,
        options: RequestOptions
    ): Pair<GetAssetOrLiveStreamIdResponse, Response>
}
