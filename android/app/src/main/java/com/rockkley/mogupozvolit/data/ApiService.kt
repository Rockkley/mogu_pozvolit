package com.rockkley.mogupozvolit.data

import com.rockkley.mogupozvolit.data.model.AppConfig
import com.rockkley.mogupozvolit.data.model.AuthResponse
import com.rockkley.mogupozvolit.data.model.ChangePasswordPayload
import com.rockkley.mogupozvolit.data.model.CurrencyResponse
import com.rockkley.mogupozvolit.data.model.IdResponse
import com.rockkley.mogupozvolit.data.model.Item
import com.rockkley.mogupozvolit.data.model.ItemPayload
import com.rockkley.mogupozvolit.data.model.ListResponse
import com.rockkley.mogupozvolit.data.model.LoginPayload
import com.rockkley.mogupozvolit.data.model.RegisterPayload
import com.rockkley.mogupozvolit.data.model.RegisterResponse
import com.rockkley.mogupozvolit.data.model.ResetPasswordPayload
import com.rockkley.mogupozvolit.data.model.TelegramAuthPayload
import com.rockkley.mogupozvolit.data.model.UnlinkTelegramPayload
import com.rockkley.mogupozvolit.data.model.UserProfile
import com.rockkley.mogupozvolit.data.model.UpdateUserPayload
import com.rockkley.mogupozvolit.data.model.CalculateResult
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.HTTP
import retrofit2.http.PATCH
import retrofit2.http.POST
import retrofit2.http.Url

/** All URLs are supplied by the repository so the server can be configured at first launch. */
interface ApiService {
    @GET suspend fun config(@Url url: String): AppConfig
    @GET suspend fun currencies(@Url url: String): CurrencyResponse
    @POST suspend fun login(@Url url: String, @Body body: LoginPayload): AuthResponse
    @POST suspend fun register(@Url url: String, @Body body: RegisterPayload): RegisterResponse
    @POST suspend fun resetPassword(@Url url: String, @Body body: ResetPasswordPayload)
    @POST suspend fun telegramLogin(@Url url: String, @Body body: TelegramAuthPayload): AuthResponse
    @POST suspend fun logout(@Url url: String)

    @GET suspend fun profile(@Url url: String): UserProfile
    @PATCH suspend fun updateProfile(@Url url: String, @Body body: UpdateUserPayload)
    @PATCH suspend fun changePassword(@Url url: String, @Body body: ChangePasswordPayload)
    @POST suspend fun linkTelegram(@Url url: String, @Body body: TelegramAuthPayload)
    @HTTP(method = "DELETE", hasBody = true)
    suspend fun unlinkTelegram(@Url url: String, @Body body: UnlinkTelegramPayload)

    @GET suspend fun listItems(@Url url: String): ListResponse<Item>
    @POST suspend fun addItem(@Url url: String, @Body body: ItemPayload): IdResponse
    @HTTP(method = "DELETE")
    suspend fun deleteItem(@Url url: String)
    @GET suspend fun calculate(@Url url: String): CalculateResult
}
