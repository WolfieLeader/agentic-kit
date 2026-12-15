import { useForm } from "react-hook-form";

export function Signup() {
  const { register, handleSubmit } = useForm<{ email: string }>();
  return (
    <form onSubmit={handleSubmit(() => {})}>
      <label>
        Email
        <input {...register("email")} />
      </label>
    </form>
  );
}
