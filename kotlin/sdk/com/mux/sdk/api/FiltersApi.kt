package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface FiltersApi {
    /** GET /data/v1/filters */
    suspend fun listFilters(
        options: RequestOptions
    ): ListFiltersResponse

    /** GET /data/v1/filters */
    suspend fun listFiltersWithResponse(
        options: RequestOptions
    ): Pair<ListFiltersResponse, Response>

    /** GET /data/v1/filters/{FILTER_ID} */
    suspend fun listFilterValues(
        FILTERID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): ListFilterValuesResponse

    /** GET /data/v1/filters/{FILTER_ID} */
    suspend fun listFilterValuesWithResponse(
        FILTERID: String,
        limit: Int?,
        page: Int?,
        filters]: List<String>?,
        timeframe]: List<String>?,
        options: RequestOptions
    ): Pair<ListFilterValuesResponse, Response>
}
